package com.ubunatic.smarthome.core

import java.util.concurrent.CompletableFuture

/**
 * API 26-safe replacement for `CompletableFuture.exceptionallyCompose` (Java 12; Android only has it from API 33).
 *
 * A normal completion passes through unchanged and [fallback] is not called. A failure is handed to [fallback],
 * and the future it returns completes the result, the same as `exceptionallyCompose`.
 */
fun <T> CompletableFuture<T>.recoverWithFuture(
    fallback: (Throwable) -> CompletableFuture<T>,
): CompletableFuture<T> =
    handle { value, error ->
        if (error == null) CompletableFuture.completedFuture(value) else fallback(error)
    }.thenCompose { it }
