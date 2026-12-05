package ge.mo.lin.feature.mine

/**
 * 表格单元格的 spoiler 持久化 scope。
 *
 * 原先 scope 只用 "td{row}_{col}"：同一条消息里有两张表时，两张表的 (0,0) 单元格
 * 共用一个持久化 key，揭开一张表的格子另一张也跟着揭开。scope 必须带上表序号。
 */
object ChatTableSpoilerScope {
    fun header(tableIndex: Int, column: Int): String = "tbl${tableIndex}-th$column"

    fun cell(tableIndex: Int, row: Int, column: Int): String = "tbl${tableIndex}-td${row}_$column"
}
