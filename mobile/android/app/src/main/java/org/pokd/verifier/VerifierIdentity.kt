package org.pokd.verifier

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import java.io.File
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

/**
 * Ed25519 verifier identity.
 *
 * The Ed25519 key pair is generated per install. The private key bytes are
 * wrapped (AES-GCM) with a hardware-backed AndroidKeyStore key and stored in
 * app-private files; key material never leaves the device unencrypted.
 * Raw public keys are the 32-byte Ed25519 points used by the chain protocol.
 */
class VerifierIdentity(private val context: Context) {

    private val keyFile: File get() = File(context.filesDir, "verifier.wrapped")

    companion object {
        private const val WRAP_ALIAS = "pokd_wrap_key"
        private const val IV_LEN = 12
    }

    data class Identity(val publicKeyRaw: ByteArray, val did: String)

    fun loadOrCreate(did: String): Identity {
        val existing = loadSeedBytes()
        if (existing != null) {
            return Identity(Ed25519Pure.publicKey(existing), did)
        }
        // Pure Ed25519 (Ed25519Pure): device JCA providers do not reliably
        // expose KeyPairGenerator "Ed25519" (observed on API 34 emulator).
        val seed = ByteArray(32).also { java.security.SecureRandom().nextBytes(it) }
        storePrivateKeyBytes(seed)
        return Identity(Ed25519Pure.publicKey(seed), did)
    }

    fun sign(message: ByteArray): ByteArray {
        val seed = loadSeedBytes()
            ?: throw IllegalStateException("identity not initialized")
        return Ed25519Pure.sign(seed, message)
    }

    /**
     * Returns the stored 32-byte seed, migrating legacy PKCS#8-wrapped keys
     * (last 32 bytes are the seed in PKCS#8 encoding).
     */
    private fun loadSeedBytes(): ByteArray? {
        val bytes = loadPrivateKeyBytes() ?: return null
        return when {
            bytes.size == 32 -> bytes
            bytes.size > 32 -> bytes.copyOfRange(bytes.size - 32, bytes.size)
            else -> null
        }
    }

    private fun wrapKey(): SecretKey {
        val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        (ks.getEntry(WRAP_ALIAS, null) as? KeyStore.SecretKeyEntry)?.let { return it.secretKey }
        val gen = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore")
        gen.init(
            KeyGenParameterSpec.Builder(
                WRAP_ALIAS,
                KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT
            )
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .setKeySize(256)
                .build()
        )
        return gen.generateKey()
    }

    private fun loadPrivateKeyBytes(): ByteArray? {
        if (!keyFile.exists()) return null
        val stored = keyFile.readBytes()
        if (stored.size <= IV_LEN) return null
        val iv = stored.copyOfRange(0, IV_LEN)
        val cipherText = stored.copyOfRange(IV_LEN, stored.size)
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.DECRYPT_MODE, wrapKey(), GCMParameterSpec(128, iv))
        return cipher.doFinal(cipherText)
    }

    private fun storePrivateKeyBytes(bytes: ByteArray) {
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.ENCRYPT_MODE, wrapKey())
        val iv = cipher.iv
        keyFile.writeBytes(iv + cipher.doFinal(bytes))
    }
}
