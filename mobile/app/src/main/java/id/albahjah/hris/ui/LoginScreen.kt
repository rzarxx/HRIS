package id.albahjah.hris.ui

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.ui.Alignment
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material3.Checkbox
import androidx.compose.material3.CheckboxDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import id.albahjah.hris.BuildConfig
import id.albahjah.hris.data.Repository
import id.albahjah.hris.data.editSavedPassword
import id.albahjah.hris.data.toApiError
import kotlinx.coroutines.launch

/** Isian layar masuk; dipisah dari [LoginScreen] agar bisa dirender tanpa jaringan. */
data class LoginForm(
    val server: String = "",
    val identifier: String = "",
    val password: String = "",
    val mfa: String = "",
    val askMfa: Boolean = false,
    val busy: Boolean = false,
    val error: String? = null,
    /** Ingat NIPY dan kata sandi di HP ini (D64). */
    val remember: Boolean = false,
    /** Kata sandi di kolom berasal dari simpanan: tidak bisa ditampilkan. */
    val passwordSaved: Boolean = false,
    /** Ada akun yang diingat di HP ini, jadi tampilkan "Gunakan akun lain". */
    val savedAccount: Boolean = false,
)

/** Layar masuk. NIPY dan kata sandi yang diingat langsung terisi (D64). */
@Composable
fun LoginScreen(
    repository: Repository,
    crash: String?,
    onDismissCrash: () -> Unit,
    onLoggedIn: () -> Unit,
) {
    val scope = rememberCoroutineScope()
    val clipboard = LocalClipboardManager.current
    val saved = repository.savedLogin
    var server by rememberSaveable { mutableStateOf(repository.serverUrl) }
    var identifier by rememberSaveable { mutableStateOf(saved?.identifier.orEmpty()) }
    // Bawaan dicentang: HP presensi milik pribadi dan terdaftar per Pejuang (D64).
    var rememberMe by rememberSaveable { mutableStateOf(true) }
    var password by rememberSaveable { mutableStateOf(saved?.password().orEmpty()) }
    var passwordSaved by rememberSaveable { mutableStateOf(password.isNotEmpty()) }
    var mfa by rememberSaveable { mutableStateOf("") }
    var askMfa by rememberSaveable { mutableStateOf(false) }
    var busy by rememberSaveable { mutableStateOf(false) }
    var error by rememberSaveable { mutableStateOf<String?>(null) }

    var forgot by rememberSaveable { mutableStateOf(false) }

    // Footer bisa diubah super admin; dimuat tanpa login dan disimpan untuk tampilan luring.
    LaunchedEffect(Unit) { repository.refreshBranding() }
    if (forgot) {
        ForgotPasswordScreen(
            repository,
            server,
            identifier,
            onBack = { forgot = false },
            onReset = {
                // Kata sandi tersimpan sudah tidak berlaku setelah reset (D78).
                saved?.forgetPassword()
                password = ""
                passwordSaved = false
                error = null
            },
        )
        return
    }

    fun submit(fromSaved: Boolean) {
        if (busy) return
        busy = true
        error = null
        scope.launch {
            try {
                repository.login(server, identifier, password, if (askMfa) mfa else null)
                if (rememberMe) saved?.save(identifier, password) else saved?.clear()
                onLoggedIn()
            } catch (e: Exception) {
                val err = e.toApiError()
                if (err.code == "AUTH_MFA_REQUIRED" || err.code == "AUTH_MFA_INVALID") askMfa = true
                if (fromSaved && err.code == "AUTH_INVALID_CREDENTIALS") {
                    // Kata sandi diganti di tempat lain (mis. reset lewat email): simpanan lama dibuang.
                    saved?.forgetPassword()
                    password = ""
                    passwordSaved = false
                    error = "Kata sandi tersimpan sudah tidak berlaku. Masukkan kata sandi terbaru."
                } else {
                    error = err.message
                }
            } finally {
                busy = false
            }
        }
    }

    LoginContent(
        footer = repository.prefs.footer,
        form = LoginForm(
            server, identifier, password, mfa, askMfa, busy, error, rememberMe,
            passwordSaved = passwordSaved,
            savedAccount = saved?.identifier != null,
        ),
        showServer = BuildConfig.SERVER_EDITABLE,
        version = BuildConfig.VERSION_NAME,
        crash = crash,
        onCopyCrash = { crash?.let { clipboard.setText(AnnotatedString(it)) } },
        onDismissCrash = onDismissCrash,
        onServer = { server = it },
        onIdentifier = {
            identifier = it
            // Kata sandi tersimpan milik akun yang diingat; akun lain harus mengetik kata sandinya sendiri.
            if (passwordSaved && it != saved?.identifier) {
                password = ""
                passwordSaved = false
            }
        },
        onPassword = {
            if (passwordSaved) {
                passwordSaved = false
                password = editSavedPassword(password, it)
            } else {
                password = it
            }
        },
        onMfa = { mfa = it.filter(Char::isDigit).take(6) },
        onRemember = { rememberMe = it },
        onForgot = {
            error = null
            forgot = true
        },
        onSubmit = { submit(fromSaved = passwordSaved) },
        onOtherAccount = {
            saved?.clear()
            identifier = ""
            password = ""
            passwordSaved = false
            rememberMe = true
            askMfa = false
            mfa = ""
            error = null
        },
    )
}

@Composable
fun LoginContent(
    form: LoginForm,
    showServer: Boolean,
    version: String,
    crash: String?,
    onCopyCrash: () -> Unit,
    onDismissCrash: () -> Unit,
    onServer: (String) -> Unit,
    onIdentifier: (String) -> Unit,
    onPassword: (String) -> Unit,
    onMfa: (String) -> Unit,
    onSubmit: () -> Unit,
    footer: String? = null,
    onForgot: () -> Unit = {},
    onRemember: (Boolean) -> Unit = {},
    onOtherAccount: () -> Unit = {},
) {
    StatusBarIcons(dark = true)
    var showPassword by rememberSaveable { mutableStateOf(false) }
    val canSubmit = form.identifier.isNotBlank() && form.password.isNotEmpty() &&
        (!showServer || form.server.isNotBlank()) && (!form.askMfa || form.mfa.length == 6)

    Box(Modifier.fillMaxSize().background(Hc.Surface)) {
    Column(
        Modifier
            .fillMaxSize()
            .imePadding()
            .verticalScroll(rememberScrollState())
            .statusBarsPadding(),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Column(
            ContentWidth.fillMaxWidth().padding(start = 24.dp, end = 24.dp, top = 48.dp, bottom = 24.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Column {
                AppLogo(size = 72.dp)
                Spacer(Modifier.height(28.dp))
                Text("Selamat datang", style = MaterialTheme.typography.headlineMedium, color = Hc.Ink)
                Spacer(Modifier.height(6.dp))
                Text(
                    "Masuk ke HRIS Al Bahjah untuk presensi, pengajuan, dan slip ubar.",
                    style = MaterialTheme.typography.bodyLarge,
                    color = Hc.InkSoft,
                )
                Spacer(Modifier.height(32.dp))
                Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
                    Field(
                        value = form.identifier,
                        onChange = onIdentifier,
                        label = "NIPY, email, atau nomor WA",
                        icon = Icons.Filled.Person,
                        keyboard = KeyboardOptions(keyboardType = KeyboardType.Email, imeAction = ImeAction.Next),
                    )
                    Field(
                        value = form.password,
                        onChange = onPassword,
                        label = "Kata sandi",
                        icon = Icons.Filled.Lock,
                        keyboard = KeyboardOptions(
                            keyboardType = KeyboardType.Password,
                            imeAction = if (form.askMfa) ImeAction.Next else ImeAction.Done,
                        ),
                        hidden = form.passwordSaved || !showPassword,
                        onDone = { if (canSubmit) onSubmit() },
                        // Kata sandi tersimpan tidak bisa ditampilkan, agar tidak terbaca orang lain yang memegang HP.
                        trailing = { if (!form.passwordSaved) PasswordEye(showPassword) { showPassword = !showPassword } },
                    )
                    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                        Row(
                            Modifier.weight(1f).clip(RoundedCornerShape(12.dp))
                                .toggleable(value = form.remember, role = Role.Checkbox, onValueChange = onRemember)
                                .padding(end = 8.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Checkbox(
                                checked = form.remember,
                                onCheckedChange = null,
                                colors = CheckboxDefaults.colors(checkedColor = Hc.Brand),
                                modifier = Modifier.padding(12.dp),
                            )
                            Text("Ingat NIPY dan kata sandi", style = MaterialTheme.typography.bodyMedium, color = Hc.Ink)
                        }
                        if (!form.askMfa) {
                            TextButton(onClick = onForgot) {
                                Text("Lupa kata sandi?", style = MaterialTheme.typography.labelLarge, color = Hc.BrandDark)
                            }
                        }
                    }
                    if (form.askMfa) {
                        Field(
                            value = form.mfa,
                            onChange = onMfa,
                            label = "Kode autentikator (6 digit)",
                            icon = HrisIcons.Shield,
                            keyboard = KeyboardOptions(keyboardType = KeyboardType.NumberPassword, imeAction = ImeAction.Done),
                            onDone = { if (canSubmit) onSubmit() },
                        )
                    }
                    if (form.error != null) {
                        StatusBanner(Tone.Danger, Icons.Filled.Warning, "Belum bisa masuk", form.error)
                    }
                    PrimaryButton(
                        text = "Masuk",
                        onClick = onSubmit,
                        enabled = canSubmit,
                        loading = form.busy,
                        modifier = Modifier.padding(top = 8.dp),
                    )
                    if (form.savedAccount) {
                        TextButton(onClick = onOtherAccount, modifier = Modifier.align(Alignment.CenterHorizontally)) {
                            Text("Gunakan akun lain", style = MaterialTheme.typography.labelLarge, color = Hc.BrandDark)
                        }
                    }
                }
            }

            if (showServer) {
                SectionCard {
                    Text("Mode pengembang", style = MaterialTheme.typography.titleSmall, color = Hc.Ink)
                    Text(
                        "Alamat API server develop. Hanya muncul di build debug.",
                        style = MaterialTheme.typography.bodySmall,
                        color = Hc.InkSoft,
                    )
                    Spacer(Modifier.height(12.dp))
                    Field(
                        value = form.server,
                        onChange = onServer,
                        label = "Alamat server",
                        icon = Icons.Filled.Settings,
                        placeholder = "http://192.168.1.10:8080",
                        keyboard = KeyboardOptions(keyboardType = KeyboardType.Uri, imeAction = ImeAction.Done),
                    )
                }
            }

            if (crash != null) CrashNotice(crash, onCopyCrash, onDismissCrash)

            Text(
                "Versi $version · Data Anda dilindungi sesuai UU PDP",
                style = MaterialTheme.typography.labelSmall,
                color = Fg.Gray500,
                textAlign = TextAlign.Center,
                modifier = Modifier.fillMaxWidth().padding(top = 8.dp),
            )
            AppFooter(footer, Modifier.navigationBarsPadding())
        }
    }
    StatusBarScrim(Hc.Surface)
    }
}

/** Tahap layar Lupa kata sandi (D30, D78). */
enum class ForgotStage {
    /** Isi NIPY, email, atau nomor WA lalu pilih cara. */
    Ask,
    /** Kode OTP sudah dikirim ke email; isi kode dan kata sandi baru. */
    Code,
    /** Tanpa email: isi kata sandi baru, lalu verifikasi wajah dari HP ini. */
    FacePassword,
    /** Kata sandi baru tersimpan. */
    Done,
}

/** Isian layar Lupa kata sandi; dipisah agar bisa dirender tanpa jaringan. */
data class ForgotForm(
    val stage: ForgotStage = ForgotStage.Ask,
    val identifier: String = "",
    val code: String = "",
    val password: String = "",
    val confirm: String = "",
    val busy: Boolean = false,
    val error: String? = null,
    val notice: String? = null,
)

/** Pemeriksaan kata sandi baru di HP sebelum dikirim; server tetap memeriksa ulang. */
fun newPasswordProblem(password: String, confirm: String): String? = when {
    password.length < 6 -> "Kata sandi baru minimal 6 karakter."
    password != confirm -> "Ulangi kata sandi belum sama."
    else -> null
}

/**
 * Lupa kata sandi (D30, D78): kode OTP lewat email, atau verifikasi wajah dari HP yang sudah disetujui
 * bila akun tidak punya email. Keduanya tanpa menghubungi SDM.
 */
@Composable
fun ForgotPasswordScreen(
    repository: Repository,
    server: String,
    initialIdentifier: String,
    onBack: () -> Unit,
    onReset: () -> Unit,
) {
    val scope = rememberCoroutineScope()
    var stage by rememberSaveable { mutableStateOf(ForgotStage.Ask) }
    var identifier by rememberSaveable { mutableStateOf(initialIdentifier) }
    var code by rememberSaveable { mutableStateOf("") }
    var password by rememberSaveable { mutableStateOf("") }
    var confirm by rememberSaveable { mutableStateOf("") }
    var busy by rememberSaveable { mutableStateOf(false) }
    var error by rememberSaveable { mutableStateOf<String?>(null) }
    var notice by rememberSaveable { mutableStateOf<String?>(null) }
    var faceActive by rememberSaveable { mutableStateOf(false) }

    fun launchBusy(block: suspend () -> Unit) {
        if (busy) return
        busy = true
        error = null
        scope.launch {
            try {
                block()
            } catch (e: Exception) {
                error = e.toApiError().message
            } finally {
                busy = false
            }
        }
    }

    if (faceActive) {
        BackHandler { faceActive = false }
        FaceCheckScreen(
            title = "Atur ulang kata sandi",
            loadChallenge = { repository.passwordFaceChallenge(server, identifier) },
            send = { challenge, selfie, gesture, risk ->
                repository.passwordFaceReset(identifier, password, challenge, selfie, gesture, risk)
                onReset()
                FaceCheckDone("Kata sandi baru tersimpan", "Silakan masuk dengan kata sandi baru. Semua sesi lama sudah dikeluarkan.", "Masuk sekarang")
            },
            onClose = { faceActive = false },
            onDone = onBack,
        )
        return
    }

    BackHandler {
        if (stage == ForgotStage.Ask || stage == ForgotStage.Done) onBack() else {
            stage = ForgotStage.Ask
            error = null
        }
    }
    ForgotPasswordContent(
        form = ForgotForm(stage, identifier, code, password, confirm, busy, error, notice),
        onIdentifier = { identifier = it },
        onCode = { code = it.filter(Char::isDigit).take(6) },
        onPassword = { password = it },
        onConfirm = { confirm = it },
        onBack = onBack,
        onSendCode = {
            if (identifier.isNotBlank()) launchBusy {
                notice = repository.forgotPassword(server, identifier)
                code = ""
                stage = ForgotStage.Code
            }
        },
        onUseFace = {
            error = null
            stage = ForgotStage.FacePassword
        },
        onSubmitCode = {
            val problem = if (code.length != 6) "Kode berisi 6 angka dari email." else newPasswordProblem(password, confirm)
            if (problem != null) error = problem else launchBusy {
                repository.resetPasswordWithCode(server, identifier, code, password)
                onReset()
                stage = ForgotStage.Done
            }
        },
        onStartFace = {
            val problem = newPasswordProblem(password, confirm)
            if (problem != null) error = problem else {
                error = null
                faceActive = true
            }
        },
    )
}

@Composable
fun ForgotPasswordContent(
    form: ForgotForm,
    onIdentifier: (String) -> Unit,
    onCode: (String) -> Unit,
    onPassword: (String) -> Unit,
    onConfirm: (String) -> Unit,
    onBack: () -> Unit,
    onSendCode: () -> Unit,
    onUseFace: () -> Unit,
    onSubmitCode: () -> Unit,
    onStartFace: () -> Unit,
) {
    Column(Modifier.fillMaxSize().background(Hc.Canvas)) {
        TopBar("Lupa kata sandi", onBack)
        Column(
            ContentWidth.fillMaxWidth()
                .align(Alignment.CenterHorizontally)
                .imePadding()
                .verticalScroll(rememberScrollState())
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            when (form.stage) {
                ForgotStage.Ask -> {
                    SectionCard {
                        Text(
                            "Tulis NIPY, email, atau nomor WA Anda, lalu pilih cara membuat kata sandi baru.",
                            style = MaterialTheme.typography.bodyMedium,
                            color = Hc.InkSoft,
                        )
                        Spacer(Modifier.height(16.dp))
                        Field(
                            value = form.identifier,
                            onChange = onIdentifier,
                            label = "NIPY, email, atau nomor WA",
                            icon = Icons.Filled.Person,
                            keyboard = KeyboardOptions(keyboardType = KeyboardType.Email, imeAction = ImeAction.Done),
                            onDone = onSendCode,
                        )
                    }
                    if (form.error != null) StatusBanner(Tone.Danger, Icons.Filled.Warning, "Belum terkirim", form.error)
                    PrimaryButton(
                        text = "Kirim kode ke email",
                        onClick = onSendCode,
                        enabled = form.identifier.isNotBlank(),
                        loading = form.busy,
                        modifier = Modifier.padding(top = 4.dp),
                    )
                    Text(
                        "Tidak punya email atau tidak bisa membukanya? Verifikasi wajah dari HP yang biasa Anda pakai presensi.",
                        style = MaterialTheme.typography.bodySmall,
                        color = Hc.InkSoft,
                        modifier = Modifier.padding(top = 8.dp),
                    )
                    SecondaryButton(text = "Verifikasi wajah di HP ini", onClick = { if (form.identifier.isNotBlank()) onUseFace() })
                }
                ForgotStage.Code -> {
                    StatusBanner(Tone.Success, Icons.Filled.CheckCircle, "Periksa email Anda", form.notice ?: "Kode dikirim ke email terdaftar.")
                    SectionCard {
                        Text(
                            "Masukkan 6 angka kode dari email beserta kata sandi baru. Kode berlaku 1 jam dan hangus setelah 5 kali salah. Periksa juga folder spam.",
                            style = MaterialTheme.typography.bodyMedium,
                            color = Hc.InkSoft,
                        )
                        Spacer(Modifier.height(16.dp))
                        Field(
                            value = form.code,
                            onChange = onCode,
                            label = "Kode dari email",
                            icon = Icons.Filled.Lock,
                            keyboard = KeyboardOptions(keyboardType = KeyboardType.NumberPassword, imeAction = ImeAction.Next),
                        )
                        Spacer(Modifier.height(12.dp))
                        NewPasswordFields(form, onPassword, onConfirm, onSubmitCode)
                    }
                    if (form.error != null) StatusBanner(Tone.Danger, Icons.Filled.Warning, "Belum tersimpan", form.error)
                    PrimaryButton(text = "Simpan kata sandi baru", onClick = onSubmitCode, loading = form.busy, modifier = Modifier.padding(top = 4.dp))
                    TextButton(onClick = onSendCode, enabled = !form.busy, modifier = Modifier.fillMaxWidth()) {
                        Text("Kirim ulang kode", color = Hc.BrandDark)
                    }
                    TextButton(onClick = onUseFace, enabled = !form.busy, modifier = Modifier.fillMaxWidth()) {
                        Text("Pakai verifikasi wajah", color = Hc.BrandDark)
                    }
                }
                ForgotStage.FacePassword -> {
                    SectionCard {
                        Text(
                            "Buat kata sandi baru, lalu cocokkan wajah Anda. Hanya bisa dari HP yang sudah disetujui untuk akun ${form.identifier.trim()} dan wajah yang sudah didaftarkan.",
                            style = MaterialTheme.typography.bodyMedium,
                            color = Hc.InkSoft,
                        )
                        Spacer(Modifier.height(16.dp))
                        NewPasswordFields(form, onPassword, onConfirm, onStartFace)
                    }
                    if (form.error != null) StatusBanner(Tone.Danger, Icons.Filled.Warning, "Periksa isian", form.error)
                    PrimaryButton(text = "Lanjut verifikasi wajah", onClick = onStartFace, modifier = Modifier.padding(top = 4.dp))
                }
                ForgotStage.Done -> {
                    StatusBanner(
                        Tone.Success,
                        Icons.Filled.CheckCircle,
                        "Kata sandi baru tersimpan",
                        "Silakan masuk dengan kata sandi baru. Semua sesi lama sudah dikeluarkan dan akun yang terkunci sudah dibuka.",
                    )
                    PrimaryButton(text = "Kembali ke halaman masuk", onClick = onBack, modifier = Modifier.padding(top = 8.dp))
                }
            }
        }
    }
}

@Composable
private fun NewPasswordFields(form: ForgotForm, onPassword: (String) -> Unit, onConfirm: (String) -> Unit, onDone: () -> Unit) {
    Field(
        value = form.password,
        onChange = onPassword,
        label = "Kata sandi baru",
        icon = Icons.Filled.Lock,
        hidden = true,
        keyboard = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Next),
    )
    Spacer(Modifier.height(12.dp))
    Field(
        value = form.confirm,
        onChange = onConfirm,
        label = "Ulangi kata sandi baru",
        icon = Icons.Filled.Lock,
        hidden = true,
        keyboard = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
        onDone = onDone,
    )
}

@Composable
private fun Field(
    value: String,
    onChange: (String) -> Unit,
    label: String,
    icon: ImageVector,
    keyboard: KeyboardOptions,
    hidden: Boolean = false,
    placeholder: String? = null,
    onDone: (() -> Unit)? = null,
    trailing: (@Composable () -> Unit)? = null,
) {
    OutlinedTextField(
        value = value,
        onValueChange = onChange,
        label = { Text(label) },
        placeholder = { if (placeholder != null) Text(placeholder, color = Fg.Gray500) },
        leadingIcon = { Icon(icon, contentDescription = null, tint = Hc.InkSoft) },
        trailingIcon = trailing,
        singleLine = true,
        visualTransformation = if (hidden) PasswordVisualTransformation() else VisualTransformation.None,
        keyboardOptions = keyboard,
        keyboardActions = KeyboardActions(onDone = { onDone?.invoke() }),
        shape = MaterialTheme.shapes.medium,
        colors = OutlinedTextFieldDefaults.colors(
            focusedBorderColor = Hc.Brand,
            unfocusedBorderColor = Color.Transparent,
            focusedLabelColor = Hc.BrandDark,
            unfocusedLabelColor = Hc.InkSoft,
            cursorColor = Hc.Brand,
            focusedContainerColor = Hc.Surface,
            unfocusedContainerColor = Hc.Field,
        ),
        modifier = Modifier.fillMaxWidth(),
    )
}
