package com.ubunatic.smarthome.core

import org.junit.jupiter.api.Assertions.assertEquals
import org.junit.jupiter.api.Assertions.assertFalse
import org.junit.jupiter.api.Assertions.assertSame
import org.junit.jupiter.api.Assertions.assertThrows
import org.junit.jupiter.api.Test
import java.util.concurrent.CompletableFuture
import java.util.concurrent.ExecutionException

class FutureRecoveryTest {

    @Test
    fun `successful future passes its value through without calling the fallback`() {
        var fallbackCalled = false
        val future = CompletableFuture.completedFuture("ok").recoverWithFuture {
            fallbackCalled = true
            CompletableFuture.completedFuture("fallback")
        }

        assertEquals("ok", future.get())
        assertFalse(fallbackCalled)
    }

    @Test
    fun `failed future is recovered by the fallback future and receives the error`() {
        val boom = IllegalStateException("boom")
        var seen: Throwable? = null
        val source = CompletableFuture<String>().apply { completeExceptionally(boom) }

        val future = source.recoverWithFuture { error ->
            seen = error
            CompletableFuture.completedFuture("fallback")
        }

        assertEquals("fallback", future.get())
        assertSame(boom, seen)
    }

    @Test
    fun `failure of an upstream stage is recovered too`() {
        var fallbackCalls = 0
        val future = CompletableFuture.completedFuture("raw")
            .thenApply<String> { throw IllegalArgumentException("bad input") }
            .recoverWithFuture {
                fallbackCalls++
                CompletableFuture.completedFuture("fallback")
            }

        assertEquals("fallback", future.get())
        assertEquals(1, fallbackCalls)
    }

    @Test
    fun `failure of the fallback future is propagated`() {
        val future = CompletableFuture<String>()
            .apply { completeExceptionally(IllegalStateException("first")) }
            .recoverWithFuture {
                CompletableFuture<String>().apply { completeExceptionally(IllegalStateException("second")) }
            }

        val thrown = assertThrows(ExecutionException::class.java) { future.get() }
        assertEquals("second", thrown.cause?.message)
    }
}
