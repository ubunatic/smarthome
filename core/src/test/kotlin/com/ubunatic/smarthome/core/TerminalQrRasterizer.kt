package com.ubunatic.smarthome.core

import com.google.zxing.BinaryBitmap
import com.google.zxing.DecodeHintType
import com.google.zxing.client.j2se.BufferedImageLuminanceSource
import com.google.zxing.common.HybridBinarizer
import com.google.zxing.qrcode.QRCodeReader
import java.awt.Color
import java.awt.image.BufferedImage

/**
 * Renders Unicode terminal characters (Half-blocks, Quadrants, Sextants, 1x1 Blocks)
 * to a bitmap / BufferedImage simulating terminal cell rendering, and tests end-to-end
 * scanning with ZXing QR decoder.
 */
object TerminalQrRasterizer {

    // Unicode sextant mapping (6-bit mask -> rune)
    // Bits: 1=TL(1), 2=TR(2), 3=ML(4), 4=MR(8), 5=BL(16), 6=BR(32)
    private val SEXTANT_RUNES = intArrayOf(
        0x0020, 0x1FB00, 0x1FB01, 0x1FB02, 0x1FB03, 0x1FB04, 0x1FB05, 0x1FB06,
        0x1FB07, 0x1FB08, 0x1FB09, 0x1FB0A, 0x1FB0B, 0x1FB0C, 0x1FB0D, 0x1FB0E,
        0x1FB0F, 0x1FB10, 0x1FB11, 0x1FB12, 0x1FB13, 0x258C, 0x1FB14, 0x1FB15,
        0x1FB16, 0x1FB17, 0x1FB18, 0x1FB19, 0x1FB1A, 0x1FB1B, 0x1FB1C, 0x1FB1D,
        0x1FB1E, 0x1FB1F, 0x1FB20, 0x1FB21, 0x1FB22, 0x1FB23, 0x1FB24, 0x1FB25,
        0x1FB26, 0x1FB27, 0x2590, 0x1FB28, 0x1FB29, 0x1FB2A, 0x1FB2B, 0x1FB2C,
        0x1FB2D, 0x1FB2E, 0x1FB2F, 0x1FB30, 0x1FB31, 0x1FB32, 0x1FB33, 0x1FB34,
        0x1FB35, 0x1FB36, 0x1FB37, 0x1FB38, 0x1FB39, 0x1FB3A, 0x1FB3B, 0x2588,
    )

    private val RUNE_TO_SEXTANT_MASK = buildMap {
        SEXTANT_RUNES.forEachIndexed { mask, codePoint ->
            put(codePoint, mask)
        }
    }

    private val QUADRANT_RUNES = intArrayOf(
        ' '.code, '▗'.code, '▖'.code, '▄'.code,
        '▝'.code, '▐'.code, '▞'.code, '▟'.code,
        '▘'.code, '▚'.code, '▌'.code, '▙'.code,
        '▀'.code, '▜'.code, '▛'.code, '█'.code,
    )

    private val RUNE_TO_QUADRANT_MASK = buildMap {
        QUADRANT_RUNES.forEachIndexed { mask, codePoint ->
            put(codePoint, mask)
        }
    }

    enum class Format {
        HALF_BLOCKS,
        QUADRANTS,
        SEXTANTS,
        BLOCKS,
    }

    /**
     * Renders a 2D boolean module matrix into terminal lines (replicating Go `internal/termqr`).
     */
    fun renderMatrix(
        matrix: List<BooleanArray>,
        format: Format = Format.HALF_BLOCKS,
        invert: Boolean = false,
        quietZone: Int = 2,
    ): List<String> {
        val h = matrix.size
        if (h == 0) return emptyList()
        val w = matrix[0].size
        if (w == 0) return emptyList()

        val totalH = h + 2 * quietZone
        val totalW = w + 2 * quietZone

        fun getModule(x: Int, y: Int): Boolean {
            val mx = x - quietZone
            val my = y - quietZone
            val dark = if (mx in 0 until w && my in 0 until h) {
                matrix[my][mx]
            } else {
                false
            }
            return if (invert) !dark else dark
        }

        val lines = mutableListOf<String>()

        when (format) {
            Format.SEXTANTS -> {
                for (y in 0 until totalH step 3) {
                    val sb = StringBuilder()
                    for (x in 0 until totalW step 2) {
                        val p00 = getModule(x, y)
                        val p10 = getModule(x + 1, y)
                        val p01 = getModule(x, y + 1)
                        val p11 = getModule(x + 1, y + 1)
                        val p02 = getModule(x, y + 2)
                        val p12 = getModule(x + 1, y + 2)
                        var mask = 0
                        if (p00) mask = mask or 1
                        if (p10) mask = mask or 2
                        if (p01) mask = mask or 4
                        if (p11) mask = mask or 8
                        if (p02) mask = mask or 16
                        if (p12) mask = mask or 32
                        sb.appendCodePoint(SEXTANT_RUNES[mask])
                    }
                    lines.add(sb.toString())
                }
            }
            Format.QUADRANTS -> {
                for (y in 0 until totalH step 2) {
                    val sb = StringBuilder()
                    for (x in 0 until totalW step 2) {
                        val tl = getModule(x, y)
                        val tr = getModule(x + 1, y)
                        val bl = getModule(x, y + 1)
                        val br = getModule(x + 1, y + 1)
                        var mask = 0
                        if (tl) mask = mask or 8
                        if (tr) mask = mask or 4
                        if (bl) mask = mask or 2
                        if (br) mask = mask or 1
                        sb.appendCodePoint(QUADRANT_RUNES[mask])
                    }
                    lines.add(sb.toString())
                }
            }
            Format.BLOCKS -> {
                for (y in 0 until totalH) {
                    val sb = StringBuilder()
                    for (x in 0 until totalW) {
                        if (getModule(x, y)) {
                            sb.append("██")
                        } else {
                            sb.append("  ")
                        }
                    }
                    lines.add(sb.toString())
                }
            }
            Format.HALF_BLOCKS -> {
                for (y in 0 until totalH step 2) {
                    val sb = StringBuilder()
                    for (x in 0 until totalW) {
                        val top = getModule(x, y)
                        val bottom = getModule(x, y + 1)
                        val char = when {
                            top && bottom -> '█'
                            top -> '▀'
                            bottom -> '▄'
                            else -> ' '
                        }
                        sb.append(char)
                    }
                    lines.add(sb.toString())
                }
            }
        }
        return lines
    }

    /**
     * Rasterizes terminal text lines (containing block runes) into a boolean QR module grid.
     * Handles inverted terminal polarity (where background was dark and dark QR modules were rendered as spaces / inverted).
     */
    fun rasterizeTerminalTextToModules(
        lines: List<String>,
        format: Format,
        inverted: Boolean = false,
    ): List<BooleanArray> {
        val nonBlankLines = lines.filter { it.isNotEmpty() }
        if (nonBlankLines.isEmpty()) return emptyList()

        return when (format) {
            Format.HALF_BLOCKS -> {
                val numRows = nonBlankLines.size * 2
                val numCols = nonBlankLines.maxOf { it.codePointCount(0, it.length) }
                val grid = List(numRows) { BooleanArray(numCols) }

                nonBlankLines.forEachIndexed { lineIdx, line ->
                    var col = 0
                    var i = 0
                    while (i < line.length) {
                        val cp = line.codePointAt(i)
                        var top = false
                        var bottom = false
                        when (cp.toChar()) {
                            '█' -> { top = true; bottom = true }
                            '▀' -> { top = true; bottom = false }
                            '▄' -> { top = false; bottom = true }
                            ' ' -> { top = false; bottom = false }
                        }
                        if (inverted) {
                            top = !top
                            bottom = !bottom
                        }
                        val yTop = lineIdx * 2
                        val yBottom = lineIdx * 2 + 1
                        if (yTop < numRows) grid[yTop][col] = top
                        if (yBottom < numRows) grid[yBottom][col] = bottom
                        col++
                        i += Character.charCount(cp)
                    }
                }
                grid
            }
            Format.QUADRANTS -> {
                val numRows = nonBlankLines.size * 2
                val maxChars = nonBlankLines.maxOf { it.codePointCount(0, it.length) }
                val numCols = maxChars * 2
                val grid = List(numRows) { BooleanArray(numCols) }

                nonBlankLines.forEachIndexed { lineIdx, line ->
                    var charCol = 0
                    var i = 0
                    while (i < line.length) {
                        val cp = line.codePointAt(i)
                        val mask = RUNE_TO_QUADRANT_MASK[cp] ?: 0
                        var tl = (mask and 8) != 0
                        var tr = (mask and 4) != 0
                        var bl = (mask and 2) != 0
                        var br = (mask and 1) != 0

                        if (inverted) {
                            tl = !tl
                            tr = !tr
                            bl = !bl
                            br = !br
                        }

                        val y0 = lineIdx * 2
                        val y1 = lineIdx * 2 + 1
                        val x0 = charCol * 2
                        val x1 = charCol * 2 + 1

                        if (y0 < numRows && x0 < numCols) grid[y0][x0] = tl
                        if (y0 < numRows && x1 < numCols) grid[y0][x1] = tr
                        if (y1 < numRows && x0 < numCols) grid[y1][x0] = bl
                        if (y1 < numRows && x1 < numCols) grid[y1][x1] = br

                        charCol++
                        i += Character.charCount(cp)
                    }
                }
                grid
            }
            Format.SEXTANTS -> {
                val numRows = nonBlankLines.size * 3
                val maxChars = nonBlankLines.maxOf { it.codePointCount(0, it.length) }
                val numCols = maxChars * 2
                val grid = List(numRows) { BooleanArray(numCols) }

                nonBlankLines.forEachIndexed { lineIdx, line ->
                    var charCol = 0
                    var i = 0
                    while (i < line.length) {
                        val cp = line.codePointAt(i)
                        val mask = RUNE_TO_SEXTANT_MASK[cp] ?: 0
                        var p00 = (mask and 1) != 0
                        var p10 = (mask and 2) != 0
                        var p01 = (mask and 4) != 0
                        var p11 = (mask and 8) != 0
                        var p02 = (mask and 16) != 0
                        var p12 = (mask and 32) != 0

                        if (inverted) {
                            p00 = !p00
                            p10 = !p10
                            p01 = !p01
                            p11 = !p11
                            p02 = !p02
                            p12 = !p12
                        }

                        val y0 = lineIdx * 3
                        val y1 = lineIdx * 3 + 1
                        val y2 = lineIdx * 3 + 2
                        val x0 = charCol * 2
                        val x1 = charCol * 2 + 1

                        if (y0 < numRows && x0 < numCols) grid[y0][x0] = p00
                        if (y0 < numRows && x1 < numCols) grid[y0][x1] = p10
                        if (y1 < numRows && x0 < numCols) grid[y1][x0] = p01
                        if (y1 < numRows && x1 < numCols) grid[y1][x1] = p11
                        if (y2 < numRows && x0 < numCols) grid[y2][x0] = p02
                        if (y2 < numRows && x1 < numCols) grid[y2][x1] = p12

                        charCol++
                        i += Character.charCount(cp)
                    }
                }
                grid
            }
            Format.BLOCKS -> {
                val numRows = nonBlankLines.size
                val numCols = nonBlankLines.maxOf { it.length / 2 }
                val grid = List(numRows) { BooleanArray(numCols) }

                nonBlankLines.forEachIndexed { y, line ->
                    for (x in 0 until (line.length / 2)) {
                        val chunk = line.substring(x * 2, x * 2 + 2)
                        var dark = (chunk == "██")
                        if (inverted) {
                            dark = !dark
                        }
                        if (x < numCols) grid[y][x] = dark
                    }
                }
                grid
            }
        }
    }

    /**
     * Converts a 2D boolean module grid into a BufferedImage with module scaling and quiet zone margin.
     * (Simulates rendering to screen / camera image).
     */
    fun modulesToBufferedImage(
        modules: List<BooleanArray>,
        scale: Int = 6,
        margin: Int = 4,
        darkColor: Int = Color.BLACK.rgb,
        lightColor: Int = Color.WHITE.rgb,
    ): BufferedImage {
        val h = modules.size
        val w = if (h > 0) modules[0].size else 0
        val imgW = (w + 2 * margin) * scale
        val imgH = (h + 2 * margin) * scale

        val image = BufferedImage(imgW, imgH, BufferedImage.TYPE_INT_RGB)
        val g = image.createGraphics()
        g.color = Color(lightColor)
        g.fillRect(0, 0, imgW, imgH)

        g.color = Color(darkColor)
        for (y in 0 until h) {
            val row = modules[y]
            for (x in 0 until w) {
                if (row[x]) {
                    g.fillRect((x + margin) * scale, (y + margin) * scale, scale, scale)
                }
            }
        }
        g.dispose()
        return image
    }

    /**
     * Scans a BufferedImage with ZXing QRCodeReader.
     */
    fun scanQrImage(image: BufferedImage): String {
        val source = BufferedImageLuminanceSource(image)
        val bitmap = BinaryBitmap(HybridBinarizer(source))
        val reader = QRCodeReader()
        val hints = mapOf(
            DecodeHintType.TRY_HARDER to java.lang.Boolean.TRUE,
            DecodeHintType.CHARACTER_SET to "UTF-8",
        )
        val result = reader.decode(bitmap, hints)
        return result.text
    }
}
