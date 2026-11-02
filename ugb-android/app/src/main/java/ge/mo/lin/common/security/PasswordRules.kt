package ge.mo.lin.common.security

/** Matches Go's Unicode rune count and bcrypt's 72-byte input ceiling. */
object PasswordRules {
    fun validChange(value: String): Boolean =
        value.isNotBlank() && value.codePointCount(0, value.length) in 8..64 && value.toByteArray(Charsets.UTF_8).size <= 72
}
