package ge.mo.lin.common.security

import org.junit.Assert.*
import org.junit.Test

class OutboundUrlPolicyTest {
    @Test fun publicHttpUrlsPass() {
        assertEquals("https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/a.jpg",
            OutboundUrlPolicy.httpUrl("https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/a.jpg"))
        assertEquals("http://example.com/a", OutboundUrlPolicy.httpUrl("http://example.com/a"))
    }

    @Test fun privateAndLocalHostsAreRejected() {
        assertNull(OutboundUrlPolicy.httpUrl("http://127.0.0.1:8080/x"))
        assertNull(OutboundUrlPolicy.httpUrl("http://192.168.1.10/x"))
        assertNull(OutboundUrlPolicy.httpUrl("http://10.0.0.2/x"))
        assertNull(OutboundUrlPolicy.httpUrl("http://172.16.0.1/x"))
        assertNull(OutboundUrlPolicy.httpUrl("http://localhost/x"))
        assertNull(OutboundUrlPolicy.httpUrl("http://[::1]/x"))
    }

    @Test fun nonHttpAndCredentialUrlsAreRejected() {
        assertNull(OutboundUrlPolicy.httpUrl("file:///etc/passwd"))
        assertNull(OutboundUrlPolicy.httpUrl("javascript:alert(1)"))
        assertNull(OutboundUrlPolicy.httpUrl("https://user:pass@example.com/x"))
        assertNull(OutboundUrlPolicy.httpUrl("  "))
    }
}
