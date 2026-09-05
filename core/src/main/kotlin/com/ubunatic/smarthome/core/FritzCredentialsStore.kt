package com.ubunatic.smarthome.core

data class FritzCredentials(
    val host: String = FritzBoxTr064Client.DEFAULT_HOST,
    val port: Int = FritzBoxTr064Client.DEFAULT_PORT,
    val username: String,
    val password: String,
)

interface FritzCredentialsStore {
    fun loadCredentials(): FritzCredentials?
    fun hasCredentials(): Boolean = loadCredentials() != null
    fun saveCredentials(credentials: FritzCredentials)
    fun clearCredentials()
}

class InMemoryFritzCredentialsStore(
    private var credentials: FritzCredentials? = null
) : FritzCredentialsStore {
    override fun loadCredentials(): FritzCredentials? = credentials
    override fun saveCredentials(credentials: FritzCredentials) {
        this.credentials = credentials
    }
    override fun clearCredentials() {
        this.credentials = null
    }
}
