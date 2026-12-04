package id.albahjah.hris.ui

import android.app.Activity
import android.view.WindowManager
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import id.albahjah.hris.data.FontSize
import id.albahjah.hris.data.Me

/** Melarang tangkapan layar selama layar berisi data pribadi tampil (MASTER.md §10.2). */
@Composable
fun SecureScreen() {
    val view = LocalView.current
    DisposableEffect(view) {
        val window = (view.context as? Activity)?.window
        window?.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        onDispose { window?.clearFlags(WindowManager.LayoutParams.FLAG_SECURE) }
    }
}

/** Tab Profil: avatar, nama, lalu kelompok Kontak, Akun, dan Pengaturan dalam kartu lembut. */
@Suppress("UNUSED_PARAMETER")
@Composable
@OptIn(ExperimentalMaterial3Api::class)
fun ProfileContent(
    me: Me,
    version: String,
    onBack: () -> Unit,
    onPersonalData: () -> Unit,
    onChangePassword: () -> Unit,
    onCheckUpdate: (() -> Unit)?,
    onLogout: () -> Unit,
    modifier: Modifier = Modifier,
    fontSize: FontSize = FontSize.Normal,
    onFontSize: () -> Unit = {},
    footer: String? = null,
    onChildren: () -> Unit = {},
    onEmonevResults: () -> Unit = {},
    onMessage: (String) -> Unit = {},
    onTour: () -> Unit = {},
) {
    StatusBarIcons(dark = true)
    val verified = me.deviceStatus == "approved" && me.faceEnrolled
    val clipboard = LocalClipboardManager.current
    val haptic = rememberConfirmHaptic()
    val copyContact: (String, String) -> Unit = { value, label ->
        clipboard.setText(AnnotatedString(value))
        haptic()
        onMessage("$label disalin")
    }
    val photo = LocalMyPhoto.current
    var showPhoto by rememberSaveable { mutableStateOf(false) }
    val scrollBehavior = TopAppBarDefaults.exitUntilCollapsedScrollBehavior()
    Column(
        modifier.fillMaxSize().ambientCanvas().nestedScroll(scrollBehavior.nestedScrollConnection),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        CollapsingGlassHeader("Profil", scrollBehavior)
        Column(
            Modifier.weight(1f).fillMaxWidth().verticalScroll(rememberScrollState())
                .padding(start = 16.dp, end = 16.dp, top = 8.dp, bottom = bottomContentSpace(20.dp)),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
          Column(ContentWidth.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(20.dp)) {
            Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                Box(
                    Modifier.clip(CircleShape).then(if (photo != null) Modifier.clickable { showPhoto = true } else Modifier)
                        .semantics { if (photo != null) contentDescription = "Perbesar foto profil" },
                ) { Avatar(me.fullName, size = 88.dp, photo = photo) }
                Spacer(Modifier.height(14.dp))
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp), modifier = Modifier.padding(horizontal = 24.dp)) {
                    Text(
                        me.fullName,
                        style = figmaText(20, FontWeight.Bold, tracking = -0.2f),
                        textAlign = TextAlign.Center,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                        modifier = Modifier.weight(1f, fill = false),
                    )
                    if (verified) Icon(FigmaIcons.Verified, contentDescription = "Terverifikasi", tint = Hc.Brand, modifier = Modifier.size(20.dp))
                }
                Spacer(Modifier.height(4.dp))
                Text(
                    listOfNotNull(me.position, me.subdivision.name).joinToString(" · ").ifBlank { "Pejuang Yayasan" },
                    style = figmaText(14, color = Hc.InkSoft),
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            if (me.nip.isNotBlank()) {
                Row(
                    Modifier.clip(RoundedCornerShape(100.dp)).background(Hc.Field)
                        .clickable(role = Role.Button, onClickLabel = "Salin NIPY") { copyContact(me.nip, "NIPY") }
                        .semantics { contentDescription = "NIPY ${me.nip}, ketuk untuk menyalin" }
                        .padding(start = 12.dp, end = 10.dp, top = 7.dp, bottom = 7.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(7.dp),
                ) {
                    Text("NIPY ${me.nip}", style = figmaText(12, FontWeight.SemiBold, Hc.InkSoft))
                    Icon(FigmaIcons.Copy, contentDescription = null, tint = Hc.InkSoft, modifier = Modifier.size(14.dp))
                }
            }
            ProfileGroup("Kontak") {
                ProfileRow(
                    FigmaIcons.Sms,
                    me.email?.takeIf { it.isNotBlank() } ?: "Email belum tercatat",
                    onClick = me.email?.takeIf { it.isNotBlank() }?.let { value -> { copyContact(value, "Email") } },
                )
                RowDivider()
                ProfileRow(
                    HrisIcons.Smartphone,
                    localPhone(me.phone).ifEmpty { "Nomor WA belum tercatat" },
                    onClick = me.phone?.takeIf { it.isNotBlank() }?.let { value -> { copyContact(value, "Nomor telepon") } },
                )
                RowDivider()
                ProfileRow(FigmaIcons.LocationTick, "${me.subdivision.name} · ${me.division.name}")
            }
            ProfileGroup("Akun") {
                ProfileRow(FigmaIcons.UserBold, "Data pribadi", onClick = onPersonalData)
                RowDivider()
                ProfileRow(FigmaIcons.User, "Data anak", onClick = onChildren)
                RowDivider()
                ProfileRow(FigmaIcons.MessageText, "Hasil e-monev", onClick = onEmonevResults)
                RowDivider()
                ProfileRow(HrisIcons.Smartphone, "Perangkat ini", trailing = deviceText(me.deviceStatus))
                RowDivider()
                ProfileRow(HrisIcons.FaceScan, "Data wajah", trailing = if (me.faceEnrolled) "Terdaftar" else "Belum terdaftar")
            }
            ProfileGroup("Pengaturan") {
                ProfileRow(FigmaIcons.Keyboard, "Ukuran huruf", onClick = onFontSize, trailing = fontSize.label)
                RowDivider()
                ProfileRow(FigmaIcons.StarThin, "Panduan fitur", onClick = onTour)
                RowDivider()
                ProfileRow(FigmaIcons.Setting, "Ganti kata sandi", onClick = onChangePassword, trailing = if (me.mustChangePassword) "Wajib" else null)
                RowDivider()
                ProfileRow(FigmaIcons.Scroll, "Versi aplikasi", onClick = onCheckUpdate, trailing = "v$version")
                RowDivider()
                ProfileRow(FigmaIcons.Logout, "Keluar", onClick = onLogout, danger = true)
            }
            AppFooter(footer)
          }
        }
    }
    if (showPhoto && photo != null) {
        Dialog(onDismissRequest = { showPhoto = false }) {
            Box(
                Modifier.fillMaxSize().clip(RoundedCornerShape(28.dp)).background(Color.Black.copy(alpha = 0.84f))
                    .clickable { showPhoto = false },
                contentAlignment = Alignment.Center,
            ) {
                Image(photo, contentDescription = "Foto profil ${me.fullName}", contentScale = ContentScale.Fit, modifier = Modifier.fillMaxWidth().padding(20.dp))
            }
        }
    }
}

private fun deviceText(status: String?) = when (status) {
    "approved" -> "Disetujui"
    "pending" -> "Menunggu SDM"
    else -> "Dicabut"
}

@Composable
private fun ProfileGroup(label: String, content: @Composable () -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(label, style = figmaText(14, FontWeight.SemiBold, Hc.InkSoft), modifier = Modifier.padding(start = 4.dp))
        SectionCard(padding = 4.dp) { content() }
    }
}

@Composable
private fun ProfileRow(
    icon: ImageVector,
    text: String,
    onClick: (() -> Unit)? = null,
    trailing: String? = null,
    danger: Boolean = false,
) {
    Row(
        Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(16.dp))
            .then(if (onClick != null) Modifier.clickable(role = Role.Button, onClick = onClick) else Modifier)
            .heightIn(min = 56.dp)
            .padding(horizontal = 16.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        SoftIconTile(icon, 40.dp, if (danger) Tone.Danger else null)
        Text(
            text,
            style = figmaText(15, FontWeight.Medium, if (danger) Fg.Danger else Hc.Ink),
            modifier = Modifier.weight(1f),
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
        if (trailing != null) Text(trailing, style = figmaText(13, color = Hc.InkSoft), maxLines = 1)
        if (onClick != null && !danger) Icon(FigmaIcons.ArrowRight, contentDescription = null, tint = Fg.Chevron, modifier = Modifier.size(16.dp))
    }
}


/** Isian layar ganti kata sandi; dipisah agar bisa dirender tanpa jaringan. */
data class PasswordForm(
    val current: String = "",
    val next: String = "",
    val repeat: String = "",
    val busy: Boolean = false,
    val error: String? = null,
    val done: Boolean = false,
)

/** Pesan isian sebelum dikirim ke server (aturan server: minimal 6 karakter). */
fun passwordProblem(form: PasswordForm): String? = when {
    form.next.isNotEmpty() && form.next.length < 6 -> "Minimal 6 karakter."
    form.repeat.isNotEmpty() && form.repeat != form.next -> "Kata sandi tidak sama."
    else -> null
}

@Composable
fun ChangePasswordContent(
    form: PasswordForm,
    onCurrent: (String) -> Unit,
    onNext: (String) -> Unit,
    onRepeat: (String) -> Unit,
    onSubmit: () -> Unit,
    onBack: () -> Unit,
    onFinished: () -> Unit,
    // true = masuk dengan kata sandi awal (D53): layar tidak bisa ditinggalkan selain dengan keluar.
    required: Boolean = false,
    onLogout: () -> Unit = {},
) {
    val canSubmit = form.current.isNotEmpty() && form.next.length >= 6 && form.repeat == form.next && form.next != form.current && !form.busy
    Box(Modifier.fillMaxSize().background(Fg.PageProfile)) {
        Column(Modifier.fillMaxSize().imePadding()) {
            FigmaHeader(if (required) "Buat Kata Sandi Baru" else "Ganti Kata Sandi", if (required) null else onBack)
            Column(Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(horizontal = 12.dp, vertical = 16.dp)) {
                FigmaCard(
                    title = "Kata sandi baru",
                    subtitle = if (required) {
                        "Presensi dan fitur lain dikunci sampai Anda mengganti kata sandi awal dari SDM. Buat kata sandi sendiri sekarang, minimal 6 karakter."
                    } else {
                        "Minimal 6 karakter. Setelah diganti, sesi di perangkat lain akan keluar."
                    },
                    top = 24.dp,
                    bottom = 24.dp,
                    gap = 16.dp,
                ) {
                    val lock = Icons.Filled.Lock
                    FigmaInput(
                        if (required) "Kata sandi awal" else "Kata sandi saat ini", form.current, onCurrent, lock, password = true,
                        keyboard = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Next),
                    )
                    FigmaInput(
                        "Kata sandi baru", form.next, onNext, lock, password = true,
                        error = when {
                            form.next.isNotEmpty() && form.next.length < 6 -> "Minimal 6 karakter."
                            form.next.isNotEmpty() && form.next == form.current -> "Perlu berbeda dari kata sandi saat ini."
                            else -> null
                        },
                        keyboard = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Next),
                    )
                    FigmaInput(
                        "Ulangi kata sandi baru", form.repeat, onRepeat, lock, password = true,
                        error = "Kata sandi tidak sama.".takeIf { form.repeat.isNotEmpty() && form.repeat != form.next },
                        keyboard = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
                        onDone = { if (canSubmit) onSubmit() },
                    )
                    if (form.error != null) Text(form.error, style = figmaText(13, FontWeight.Medium, Fg.Danger, lineHeight = 1.3f))
                }
            }
            // Komponen "Bottom Button": bilah putih 76dp berisi tombol utama.
            Box(Modifier.fillMaxWidth().background(Fg.Card).navigationBarsPadding().padding(horizontal = 16.dp, vertical = 14.dp)) {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    FigmaPrimaryButton("Simpan kata sandi", onSubmit, enabled = canSubmit, loading = form.busy)
                    if (required) FigmaSecondaryButton("Keluar", onLogout, Modifier.fillMaxWidth())
                }
            }
        }
        if (form.done) {
            FigmaPopup(
                icon = FigmaIcons.Setting,
                title = "Kata sandi diganti",
                body = "Gunakan kata sandi baru saat masuk berikutnya. Sesi di perangkat lain sudah dikeluarkan.",
                primary = "Selesai",
                onPrimary = onFinished,
                onDismiss = onFinished,
            )
        }
    }
}


/**
 * Pilihan ukuran huruf aplikasi. Perubahan langsung berlaku di seluruh aplikasi dan tersimpan di HP
 * ini; dikalikan dengan ukuran huruf sistem HP.
 */
@Composable
fun FontSizeContent(current: FontSize, onPick: (FontSize) -> Unit, onBack: () -> Unit) {
    Column(Modifier.fillMaxSize().background(Hc.Canvas)) {
        FigmaHeader("Ukuran huruf", onBack)
        Column(
            Modifier.weight(1f).verticalScroll(rememberScrollState()).navigationBarsPadding().padding(horizontal = 16.dp, vertical = 12.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Column(ContentWidth.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(16.dp)) {
                FigmaCard(gap = 8.dp) {
                    Text("Pratinjau", style = figmaText(12, FontWeight.SemiBold, Hc.InkSoft))
                    Text("Presensi hari ini", style = figmaText(16, FontWeight.SemiBold))
                    Text(
                        "Tulisan di seluruh aplikasi mengikuti ukuran ini. Pilih yang paling nyaman dibaca.",
                        style = figmaText(14, color = Hc.InkSoft, lineHeight = 1.5f),
                    )
                }
                Column(Modifier.selectableGroup(), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    FontSize.entries.forEach { size ->
                        FontSizeOption(size, size == current) { onPick(size) }
                    }
                }
                Text(
                    "Disimpan di HP ini. Ukuran huruf di pengaturan HP tetap ikut berlaku.",
                    style = figmaText(12, color = Hc.InkSoft, lineHeight = 1.4f),
                    textAlign = TextAlign.Center,
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        }
    }
}

@Composable
private fun FontSizeOption(size: FontSize, selected: Boolean, onClick: () -> Unit) {
    Row(
        Modifier
            .fillMaxWidth()
            .heightIn(min = 64.dp)
            .softShadow(RoundedCornerShape(18.dp), 6.dp)
            .clip(RoundedCornerShape(18.dp))
            .background(if (selected) Hc.BrandSoft else Hc.Surface)
            .then(if (selected) Modifier.border(2.dp, Hc.Brand, RoundedCornerShape(18.dp)) else Modifier)
            .selectable(selected = selected, role = Role.RadioButton, onClick = onClick)
            .padding(horizontal = 16.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        // Contoh huruf memakai ukuran tetap agar perbedaan antarpilihan terlihat.
        Box(Modifier.size(44.dp), contentAlignment = Alignment.Center) {
            Text("Aa", style = figmaText(10, FontWeight.Bold, if (selected) Hc.BrandDeep else Hc.Ink).copy(fontSize = (16 * size.scale).sp), maxLines = 1)
        }
        Text(size.label, style = figmaText(15, FontWeight.Medium, Hc.Ink), modifier = Modifier.weight(1f))
        Box(
            Modifier.size(22.dp).clip(CircleShape).border(2.dp, if (selected) Hc.Brand else Fg.Gray300, CircleShape),
            contentAlignment = Alignment.Center,
        ) {
            if (selected) Box(Modifier.size(11.dp).clip(CircleShape).background(Hc.Brand))
        }
    }
}
