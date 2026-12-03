package id.albahjah.hris.ui

import android.Manifest
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.provider.Settings
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.spring
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.core.content.ContextCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import id.albahjah.hris.data.AttendanceChallenge
import id.albahjah.hris.data.toApiError
import id.albahjah.hris.face.FaceCamera
import id.albahjah.hris.security.DeviceChecks
import id.albahjah.hris.security.DeviceRisk
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** Hasil verifikasi wajah mandiri yang ditampilkan setelah berhasil. */
data class FaceCheckDone(val title: String, val detail: String, val button: String)

private sealed interface CheckStep {
    data object Preparing : CheckStep
    data class Camera(val challenge: AttendanceChallenge) : CheckStep
    data object Sending : CheckStep
    data class Done(val done: FaceCheckDone) : CheckStep
    data class Failed(val message: String) : CheckStep
}

private fun hasCamera(context: Context) =
    ContextCompat.checkSelfPermission(context, Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED

/**
 * Verifikasi wajah mandiri (D78): menyetujui HP baru atau mengatur ulang kata sandi tanpa menunggu SDM.
 * Alurnya sama dengan presensi (pemeriksaan HP, challenge, liveness, selfie), tetapi tanpa lokasi.
 */
@Composable
fun FaceCheckScreen(
    title: String,
    loadChallenge: suspend () -> AttendanceChallenge,
    send: suspend (AttendanceChallenge, ByteArray, ByteArray, DeviceRisk) -> FaceCheckDone,
    onClose: () -> Unit,
    onDone: () -> Unit = onClose,
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var step by remember { mutableStateOf<CheckStep>(CheckStep.Preparing) }
    var attempt by remember { mutableIntStateOf(0) }
    var granted by remember { mutableStateOf(hasCamera(context)) }
    var denied by remember { mutableStateOf(false) }
    var asked by remember { mutableStateOf(false) }
    var risk by remember { mutableStateOf(DeviceRisk.CLEAN) }
    val launcher = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { ok ->
        granted = hasCamera(context)
        denied = !ok
    }
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) { granted = hasCamera(context) }

    LaunchedEffect(granted, step, attempt) {
        if (step != CheckStep.Preparing) return@LaunchedEffect
        if (!granted) {
            if (!asked) {
                asked = true
                launcher.launch(Manifest.permission.CAMERA)
            }
            return@LaunchedEffect
        }
        val checked = withContext(Dispatchers.IO) { DeviceChecks(context).check() }
        risk = checked
        if (checked.blocked) {
            step = CheckStep.Failed(checked.message)
            return@LaunchedEffect
        }
        step = try {
            CheckStep.Camera(loadChallenge())
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            CheckStep.Failed(e.toApiError().message ?: "Belum bisa dimulai. Silakan coba lagi.")
        }
    }

    BackHandler(enabled = step is CheckStep.Sending) {}

    when (val s = step) {
        CheckStep.Preparing -> if (!granted) {
            PermissionContent(
                denied = denied,
                onRequest = { launcher.launch(Manifest.permission.CAMERA) },
                onOpenSettings = {
                    context.startActivity(
                        Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", context.packageName, null))
                            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
                    )
                },
                onCancel = onClose,
                cameraOnly = true,
            )
        } else {
            ProgressContent(title, "Menyiapkan kamera", "Memeriksa keamanan HP dan meminta tantangan verifikasi dari server.", onClose)
        }
        is CheckStep.Camera -> FaceCamera(
            title = title,
            action = s.challenge.livenessAction,
            shots = 1,
            onCaptured = { photos, gesture ->
                step = CheckStep.Sending
                scope.launch {
                    step = try {
                        CheckStep.Done(send(s.challenge, photos.first(), gesture, risk))
                    } catch (e: CancellationException) {
                        throw e
                    } catch (e: Exception) {
                        CheckStep.Failed(e.toApiError().message ?: "Belum berhasil. Silakan coba lagi.")
                    }
                }
            },
            onError = { message -> step = CheckStep.Failed(message) },
            onClose = onClose,
            modifier = Modifier.fillMaxSize(),
        )
        CheckStep.Sending -> ProgressContent(
            title,
            "Memverifikasi wajah",
            "Memeriksa keamanan HP dan mencocokkan wajah dengan data terdaftar. Jangan tutup aplikasi.",
            onClose = null,
        )
        is CheckStep.Done -> FaceCheckDoneContent(s.done, onDone)
        is CheckStep.Failed -> FailedContent(
            title = title,
            message = s.message,
            onRetry = {
                step = CheckStep.Preparing
                attempt++
            },
            onClose = onClose,
        )
    }
}

@Composable
fun FaceCheckDoneContent(done: FaceCheckDone, onDone: () -> Unit) {
    StatusBarIcons(dark = true)
    val haptic = rememberConfirmHaptic()
    val burst = remember(done) { Animatable(0.55f) }
    LaunchedEffect(done) {
        burst.animateTo(1f, spring(dampingRatio = 0.52f, stiffness = 320f))
        haptic()
    }
    CenterMessage(
        title = done.title,
        body = done.detail,
        icon = Icons.Filled.CheckCircle,
        tone = Tone.Success,
        iconScale = burst.value,
    ) {
        PrimaryButton(done.button, onClick = onDone)
    }
}
