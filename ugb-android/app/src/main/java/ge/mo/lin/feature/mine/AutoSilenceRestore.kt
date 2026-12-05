package ge.mo.lin.feature.mine

/**
 * 关掉「未关注免打扰」时恢复被自动静音的会话。
 *
 * 原先先把记录整批取出、再逐个解静音：中途失败（网络/权限）时记录已被清空，
 * 那些会话就永久停在静音，再关一次开关也救不回来。只有成功的才从待恢复里移除。
 */
object AutoSilenceRestore {
    fun remaining(ids: Collection<String>, restored: Collection<String>): Set<String> {
        if (ids.isEmpty()) return emptySet()
        val done = restored.toHashSet()
        return ids.filterNot { it in done }.toSet()
    }

    /** 全部恢复成功才算真恢复完：有失败就保留记录，下次再试。 */
    fun isComplete(ids: Collection<String>, restored: Collection<String>): Boolean =
        remaining(ids, restored).isEmpty()
}
