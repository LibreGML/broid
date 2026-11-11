package ge.mo.lin.feature.game.pool

/**
 * 球组：1–7 全色，9–15 花色，8 号既不属于任何一组。
 */
enum class BallGroup {
    SOLID,
    STRIPE,
    ;

    companion object {
        fun of(number: Int): BallGroup? = when (number) {
            in 1..7 -> SOLID
            in 9..15 -> STRIPE
            else -> null
        }
    }
}

/** 玩家 A 的座位号。 */
const val PLAYER_A = 0

/** 玩家 B 的座位号。 */
const val PLAYER_B = 1

/**
 * 一杆过程中采集到的事实，由 [PoolGameView] 的物理回调填写，规则只读它。
 */
class ShotRecord {
    /** 母球这杆是否进袋。 */
    var cuePotted = false

    /** 母球第一颗碰到的球（没碰到为 null）。 */
    var firstContact: Ball? = null

    /** 本杆进袋的目标球，按进袋先后顺序。 */
    val potted = ArrayList<Ball>()

    /** 首碰之后是否有球碰库。 */
    var railHit = false

    fun clear() {
        cuePotted = false
        firstContact = null
        potted.clear()
        railHit = false
    }
}

/**
 * 一杆打完后的裁决结果，由 [PoolGameView] 负责落实到球和界面上。
 */
class ShotVerdict(
    /** 本杆是否犯规。 */
    val foul: Boolean = false,
    /** 犯规原因（给顶部状态条/调试看）。 */
    val reason: String = "",
    /** 是否换人。 */
    val switchTurn: Boolean = false,
    /** 下一杆是否自由球（母球可拖到任意位置）。 */
    val ballInHand: Boolean = false,
    /** 是否把 8 号放回置球点。 */
    val respotEight: Boolean = false,
    /** 本杆是否结束了一局。 */
    val gameOver: Boolean = false,
    /** 胜者座位号；-1 表示没有结束。 */
    val winner: Int = -1,
)

/**
 * 精简版中八规则状态机：只做「击球合法性 / 三条犯规 / 开球有下继续 / 首颗进球定组 /
 * 8 号球处理 / 输赢」六件事，不涉及联机、比球、贴球等。
 */
class PoolGameRules {

    /** 当前该谁击球。 */
    var current: Int = PLAYER_A
        private set

    var groupA: BallGroup? = null
        private set

    var groupB: BallGroup? = null
        private set

    /** 当前击球方是否处于自由球状态。 */
    var ballInHand: Boolean = false
        private set

    /** 是否还处于开球（第一杆）状态。 */
    var isBreak: Boolean = true
        private set

    /** 本局是否已结束。 */
    var finished: Boolean = false
        private set

    /** 胜者座位号，-1 表示还没结束。 */
    var winner: Int = -1
        private set

    /** 最近一次犯规的玩家（用于状态条闪红），-1 表示没有。 */
    var lastFoulPlayer: Int = -1
        private set

    /** 最近一次犯规原因。 */
    var lastFoulReason: String = ""
        private set

    /** 犯规闪红的截止时间（毫秒）。 */
    var foulUntilMillis: Long = 0L
        private set

    fun reset() {
        current = PLAYER_A
        groupA = null
        groupB = null
        ballInHand = false
        isBreak = true
        finished = false
        winner = -1
        lastFoulPlayer = -1
        lastFoulReason = ""
        foulUntilMillis = 0L
    }

    /** 玩家所在球组；null = 未定组。 */
    fun groupOf(player: Int): BallGroup? = if (player == PLAYER_A) groupA else groupB

    /** 对手座位号。 */
    fun opponentOf(player: Int): Int = if (player == PLAYER_A) PLAYER_B else PLAYER_A

    /** 该玩家是否已经清完自己那组球（未定组永远不算清完）。 */
    fun hasCleared(player: Int, solidsLeft: Int, stripesLeft: Int): Boolean =
        when (groupOf(player)) {
            BallGroup.SOLID -> solidsLeft == 0
            BallGroup.STRIPE -> stripesLeft == 0
            null -> false
        }

    /** 顶部状态条文字，例如 "玩家 A · 全色"。 */
    fun statusText(player: Int): String {
        val who = if (player == PLAYER_A) "玩家 A" else "玩家 B"
        if (finished) {
            return when (winner) {
                player -> "$who · 胜"
                -1 -> "$who · 未定组"
                else -> "$who · 负"
            }
        }
        val group = when (groupOf(player)) {
            BallGroup.SOLID -> "全色"
            BallGroup.STRIPE -> "花色"
            null -> "未定组"
        }
        return "$who · $group"
    }

    /**
     * 裁决一杆。
     * @param solidsLeft 台面上剩余全色球数量（含本杆刚进的，调用方需在进袋后统计）
     * @param stripesLeft 台面上剩余花色球数量
     */
    fun resolve(record: ShotRecord, solidsLeft: Int, stripesLeft: Int): ShotVerdict {
        if (finished) return ShotVerdict()

        val shooter = current
        val opponent = opponentOf(shooter)
        val shooterGroup = groupOf(shooter)
        val eight = record.potted.firstOrNull { it.number == 8 }
        val pottedObjects = record.potted.filter { it.number != 8 }

        // ── 8 号球优先处理（规则 5：明确取胜/判负）──
        if (eight != null) {
            val cleared = shooterGroup != null && hasCleared(shooter, solidsLeft, stripesLeft)
            if (!cleared) {
                // 自己组没打完就进了 8 号：直接判负（标准中八，不回点）
                finished = true
                winner = opponent
                lastFoulPlayer = shooter
                lastFoulReason = "8 号提前进袋"
                foulUntilMillis = System.currentTimeMillis() + 1500L
                return ShotVerdict(
                    foul = true,
                    reason = "8 号提前进袋·判负",
                    gameOver = true,
                    winner = opponent,
                )
            }
            return if (record.cuePotted) {
                // 自己组打完，8 号和母球同时进袋：判负
                finished = true
                winner = opponent
                lastFoulPlayer = shooter
                lastFoulReason = "8 号和母球同进"
                foulUntilMillis = System.currentTimeMillis() + 1500L
                ShotVerdict(
                    foul = true,
                    reason = "8 号和母球同进·判负",
                    gameOver = true,
                    winner = opponent,
                )
            } else {
                // 自己组打完 + 合法打进 8 号：胜
                finished = true
                winner = shooter
                ShotVerdict(reason = "打进 8 号·胜", gameOver = true, winner = shooter)
            }
        }

        // ── 犯规判定（规则 1、2）──
        val foulReason = findFoul(record, shooter, shooterGroup, solidsLeft, stripesLeft)
        if (foulReason != null) {
            return foulVerdict(shooter, foulReason, respotEight = false)
        }

        // ── 开球（规则 3、4）──
        if (isBreak) {
            isBreak = false
            val solids = pottedObjects.count { BallGroup.of(it.number) == BallGroup.SOLID }
            val stripes = pottedObjects.count { BallGroup.of(it.number) == BallGroup.STRIPE }
            when {
                solids > 0 && stripes == 0 -> assignGroups(shooter, BallGroup.SOLID)
                stripes > 0 && solids == 0 -> assignGroups(shooter, BallGroup.STRIPE)
                // 双色同进：不定组，击球方继续
                else -> Unit
            }
            val keep = pottedObjects.isNotEmpty()
            if (!keep) current = opponent
            return ShotVerdict(switchTurn = !keep)
        }

        // ── 未定组时，本杆第一颗落袋的目标球定组（规则 4）──
        if (shooterGroup == null) {
            val first = pottedObjects.firstOrNull()
            val group = first?.let { BallGroup.of(it.number) }
            if (group != null) assignGroups(shooter, group)
        }

        // ── 是否继续（打进自己组的球才继续）──
        val groupNow = groupOf(shooter)
        val keep = groupNow != null && pottedObjects.any { BallGroup.of(it.number) == groupNow }
        if (!keep) current = opponent
        return ShotVerdict(switchTurn = !keep)
    }

    /** 返回 null 表示合法，否则返回犯规原因。 */
    private fun findFoul(
        record: ShotRecord,
        shooter: Int,
        shooterGroup: BallGroup?,
        solidsLeft: Int,
        stripesLeft: Int,
    ): String? {
        if (record.cuePotted) return "母球进袋"

        val first = record.firstContact ?: return "母球没碰到任何球"

        // 必须先碰自己组；自己组清完后必须先碰 8 号
        val legalTarget = when {
            first.number == 8 -> shooterGroup != null && hasCleared(shooter, solidsLeft, stripesLeft)
            shooterGroup == null -> true
            else -> BallGroup.of(first.number) == shooterGroup
        }
        if (!legalTarget) {
            return if (first.number == 8) "先碰 8 号" else "先碰对方球"
        }

        // 没进球时，至少一颗球碰库
        if (record.potted.isEmpty() && !record.railHit) return "没进球也没碰库"
        return null
    }

    private fun foulVerdict(shooter: Int, reason: String, respotEight: Boolean): ShotVerdict {
        val opponent = opponentOf(shooter)
        current = opponent
        ballInHand = true
        isBreak = false
        lastFoulPlayer = shooter
        lastFoulReason = reason
        foulUntilMillis = System.currentTimeMillis() + 1500L
        return ShotVerdict(
            foul = true,
            reason = reason,
            switchTurn = true,
            ballInHand = true,
            respotEight = respotEight,
        )
    }

    private fun assignGroups(shooter: Int, group: BallGroup) {
        val other = if (group == BallGroup.SOLID) BallGroup.STRIPE else BallGroup.SOLID
        if (shooter == PLAYER_A) {
            groupA = group
            groupB = other
        } else {
            groupB = group
            groupA = other
        }
    }

    /** 自由球放置完成后调用。 */
    fun takeBallInHand() {
        ballInHand = false
    }

    /** 联机开局：按服务端随机先手写入座位（未结束局才生效）。 */
    fun seedCurrentSeat(seat: Int) {
        if (finished) return
        current = seat.coerceIn(PLAYER_A, PLAYER_B)
    }

    /** 联机：用对端结算快照覆盖规则层（不做裁决，只恢复字段）。 */
    fun restoreFromSync(
        current: Int,
        groupA: BallGroup?,
        groupB: BallGroup?,
        ballInHand: Boolean,
        isBreak: Boolean,
        finished: Boolean,
        winner: Int,
        lastFoulPlayer: Int,
        lastFoulReason: String,
        foulUntilMillis: Long,
    ) {
        this.current = current.coerceIn(PLAYER_A, PLAYER_B)
        this.groupA = groupA
        this.groupB = groupB
        this.ballInHand = ballInHand
        this.isBreak = isBreak
        this.finished = finished
        this.winner = winner
        this.lastFoulPlayer = lastFoulPlayer
        this.lastFoulReason = lastFoulReason
        this.foulUntilMillis = foulUntilMillis
    }
}
