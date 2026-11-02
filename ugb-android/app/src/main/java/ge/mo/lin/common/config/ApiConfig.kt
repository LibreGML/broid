package ge.mo.lin.common.config

import ge.mo.lin.BuildConfig

object ApiConfig {
    const val API_PREFIX = "/api/"
    const val USER_AGREEMENT_VERSION = "2026-08-31-draft.1"
    const val PRIVACY_POLICY_VERSION = "2026-08-31-draft.1"
    const val USER_AGREEMENT_URL = "file:///android_asset/h5/agreement.html"
    const val PRIVACY_POLICY_URL = "file:///android_asset/h5/privacy.html"
    const val LIVE_PROTOCOL_URL = "file:///android_asset/h5/live_protocol.html"
    const val INFO_COLLECTION_URL = "file:///android_asset/h5/info_collection.html"
    const val SDK_SHARE_URL = "file:///android_asset/h5/sdk_share.html"
    val baseUrl: String = BuildConfig.UGB_API_BASE_URL.trimEnd('/') + "/"
}
