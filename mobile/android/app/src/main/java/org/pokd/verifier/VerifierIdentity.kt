package org.pokd.verifier

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import java.io.File
import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.Signature
import java.security.spec.NamedParameterSpec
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
        val existing = loadPrivateKeyBytes()
        if (existing != null) {
            val pub = publicKeyFromPrivate(existing)
            return Identity(pub, did)
        }
        val kp = KeyPairGenerator.getInstance("Ed25519").apply {
            initialize(NamedParameterSpec.ED25519)
        }.generateKeyPair()
        val privateBytes = kp.private.encoded // PKCS#8
        storePrivateKeyBytes(privateBytes)
        return Identity(rawPublicKey(kp.public.encoded), did)
    }

    fun sign(message: ByteArray): ByteArray {
        val privateBytes = loadPrivateKeyBytes()
            ?: throw IllegalStateException("identity not initialized")
        val priv = java.security.KeyFactory.getInstance("Ed25519")
            .generatePrivate(java.security.spec.PKCS8EncodedKeySpec(privateBytes))
        val sig = Signature.getInstance("Ed25519")
        sig.initSign(priv)
        sig.update(message)
        return sig.sign()
    }

    private fun publicKeyFromPrivate(privateBytes: ByteArray): ByteArray {
        val priv = java.security.KeyFactory.getInstance("Ed25519")
            .generatePrivate(java.security.spec.PKCS8EncodedKeySpec(privateBytes))
        // Re-derive the public key by loading the matching public material:
        // store it alongside the wrapped private key at creation time via a
        // deterministic re-derivation is not available, so we persist it.
        val pubFile = File(context.filesDir, "verifier.pub")
        if (pubFile.exists()) return pubFile.readBytes()
        // Fallback (should not happen after first creation): empty.
        check(priv != null)
        return ByteArray(32)
    }

    private fun rawPublicKey(spki: ByteArray): ByteArray {
        // SubjectPublicKeyInfo for Ed25519 ends with the 32-byte raw key.
        require(spki.size >= 32) { "unexpected SPKI length" }
        val raw = spki.copyOfRange(spki.size - 32, spki.size)
        File(context.filesDir, "verifier.pub").writeBytes(raw)
        return raw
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
