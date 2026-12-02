package id.albahjah.hris.security

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import com.google.android.play.core.integrity.IntegrityManagerFactory
import com.google.android.play.core.integrity.IntegrityTokenRequest
import com.google.android.play.core.integrity.StandardIntegrityManager.PrepareIntegrityTokenRequest
import com.google.android.play.core.integrity.StandardIntegrityManager.StandardIntegrityTokenProvider
import com.google.android.play.core.integrity.StandardIntegrityManager.StandardIntegrityTokenRequest
import id.albahjah.hris.BuildConfig
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.tasks.await
import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.spec.ECGenParameterSpec
import java.util.Base64

/**
 * Mengelola kunci instalasi ECDSA P-256 di Android Keystore serta permintaan token Play Integrity (§5.4).
 * Kunci privat tidak pernah keluar dari Keystore perangkat.
 */
class DeviceIdentity(private val context: Context) {

    private fun ensureEntry(): KeyStore.PrivateKeyEntry? = runCatching {
        val ks = KeyStore.getInstance(KEYSTORE).apply { load(null) }
        (ks.getEntry(ALIAS, null) as? KeyStore.PrivateKeyEntry)?.let { return@runCatching it }
        val gen = KeyPairGenerator.getInstance(KeyProperties.KEY_ALGORITHM_EC, KEYSTORE)
        gen.initialize(
            KeyGenParameterSpec.Builder(
                ALIAS,
                KeyProperties.PURPOSE_SIGN or KeyProperties.PURPOSE_VERIFY,
            )
                .setAlgorithmParameterSpec(ECGenParameterSpec("secp256r1"))
                .setDigests(KeyProperties.DIGEST_SHA256)
                .build(),
        )
        gen.generateKeyPair()
        ks.getEntry(ALIAS, null) as? KeyStore.PrivateKeyEntry
    }.getOrNull()

    /** Kunci publik PKIX DER dalam Base64 standar untuk dikirim saat login/registrasi perangkat. */
    fun publicKeyBase64(): String? = runCatching {
        val pub = ensureEntry()?.certificate?.publicKey?.encoded ?: return@runCatching null
        Base64.getEncoder().encodeToString(pub)
    }.getOrNull()

    /** Tanda tangan ECDSA P-256 base64url atas `HRIS-DEVICE-PROOF-V1\n<requestHash>`. */
    fun signProof(requestHash: String): String? = runCatching {
        val priv = ensureEntry()?.privateKey ?: return@runCatching null
        DeviceProof.sign(priv, requestHash)
    }.getOrNull()

    // Penyedia token Play Integrity Standard yang sudah dipanaskan; dipakai ulang antar-presensi (D76).
    private val providerLock = Mutex()
    private var provider: StandardIntegrityTokenProvider? = null

    private suspend fun standardProvider(projectNumber: Long, fresh: Boolean = false): StandardIntegrityTokenProvider =
        providerLock.withLock {
            if (fresh) provider = null
            provider ?: IntegrityManagerFactory.createStandard(context)
                .prepareIntegrityToken(PrepareIntegrityTokenRequest.builder().setCloudProjectNumber(projectNumber).build())
                .await()
                .also { provider = it }
        }

    /**
     * Memanaskan Play Integrity Standard lebih awal (saat Beranda dibuka atau kamera disiapkan), agar token
     * saat presensi keluar dalam hitungan ratusan milidetik, bukan beberapa detik (D76). Gagal diabaikan.
     */
    suspend fun warmUpIntegrity() {
        val projectNumber = BuildConfig.PLAY_CLOUD_PROJECT_NUMBER
        if (projectNumber <= 0L) return
        runCatching { standardProvider(projectNumber) }
    }

    /**
     * Meminta token Play Integrity yang diikat ke [requestHash]: API Standard lebih dulu (penyedia dipanaskan
     * ulang sekali bila kedaluwarsa), lalu API classic sebagai cadangan. Server menerima keduanya.
     * Mengembalikan null bila project number belum dikonfigurasi atau layanan Play tidak tersedia di perangkat.
     */
    suspend fun requestIntegrityToken(requestHash: String): String? {
        val projectNumber = BuildConfig.PLAY_CLOUD_PROJECT_NUMBER
        if (projectNumber <= 0L) return null
        for (fresh in listOf(false, true)) {
            runCatching {
                standardProvider(projectNumber, fresh)
                    .request(StandardIntegrityTokenRequest.builder().setRequestHash(requestHash).build())
                    .await()
                    .token()
            }.getOrNull()?.let { return it }
        }
        return runCatching {
            val manager = IntegrityManagerFactory.create(context)
            val req = IntegrityTokenRequest.builder()
                .setCloudProjectNumber(projectNumber)
                .setNonce(requestHash)
                .build()
            manager.requestIntegrityToken(req).await().token()
        }.getOrNull()
    }

    /**
     * Menghasilkan rantai sertifikat X.509 Android Key Attestation (DER Base64) untuk Jalur B (§5.4.1),
     * dengan attestationChallenge yang mengikat kunci publik instalasi perangkat dan [requestHash].
     */
    fun attestationChainBase64(requestHash: String): List<String>? = runCatching {
        val pubDer = ensureEntry()?.certificate?.publicKey?.encoded ?: return@runCatching null
        val challenge = DeviceProof.attestationChallenge(pubDer, requestHash).toByteArray(Charsets.UTF_8)
        val ks = KeyStore.getInstance(KEYSTORE).apply { load(null) }
        val gen = KeyPairGenerator.getInstance(KeyProperties.KEY_ALGORITHM_EC, KEYSTORE)
        gen.initialize(
            KeyGenParameterSpec.Builder(
                ATTEST_ALIAS,
                KeyProperties.PURPOSE_SIGN or KeyProperties.PURPOSE_VERIFY,
            )
                .setAlgorithmParameterSpec(ECGenParameterSpec("secp256r1"))
                .setDigests(KeyProperties.DIGEST_SHA256)
                .setAttestationChallenge(challenge)
                .build(),
        )
        gen.generateKeyPair()
        val chain = ks.getCertificateChain(ATTEST_ALIAS) ?: return@runCatching null
        if (chain.size < 2) return@runCatching null
        chain.map { cert -> Base64.getEncoder().encodeToString(cert.encoded) }
    }.getOrNull()

    private companion object {
        const val KEYSTORE = "AndroidKeyStore"
        const val ALIAS = "hris_device_proof_v1"
        const val ATTEST_ALIAS = "hris_key_attestation_v1"
    }
}
