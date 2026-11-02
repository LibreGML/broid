package ge.mo.lin.feature.login

import ge.mo.lin.common.network.ApiErrorMapper
import retrofit2.HttpException

/** A network outage or unavailable upstream must never accuse the user's password. */
internal fun isRejectedPassword(stage: LoginStage, error: Throwable): Boolean =
    stage == LoginStage.PASSWORD && error is HttpException &&
        error.code() in setOf(400, 401) && ApiErrorMapper.reason(error) == "AUTH_PASSWORD_INVALID"
