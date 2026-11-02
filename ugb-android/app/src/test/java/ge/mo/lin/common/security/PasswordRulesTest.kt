package ge.mo.lin.common.security

import org.junit.Assert.*
import org.junit.Test

class PasswordRulesTest {
    @Test fun changePasswordsMatchServerUnicodeAndByteLimits() {
        assertFalse(PasswordRules.validChange("1234567"))
        assertFalse(PasswordRules.validChange(" ".repeat(8)))
        assertFalse(PasswordRules.validChange("\u2003".repeat(8)))
        assertTrue(PasswordRules.validChange("  pass8  "))
        assertTrue(PasswordRules.validChange("a".repeat(64)))
        assertFalse(PasswordRules.validChange("a".repeat(65)))
        assertTrue(PasswordRules.validChange("中".repeat(24)))
        assertFalse(PasswordRules.validChange("中".repeat(25)))
        assertFalse(PasswordRules.validChange("😀".repeat(7)))
        assertTrue(PasswordRules.validChange("😀".repeat(8)))
    }
}
