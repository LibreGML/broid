package ge.mo.lin.common.base

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CoroutineExceptionHandler
import kotlinx.coroutines.CoroutineScope

abstract class BaseViewModel : ViewModel() {
    private val errorHandler = CoroutineExceptionHandler { _, throwable -> onUnhandledError(throwable) }
    protected val safeScope: CoroutineScope = CoroutineScope(viewModelScope.coroutineContext + errorHandler)

    protected open fun onUnhandledError(throwable: Throwable) = Unit
}
