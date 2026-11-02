package ge.mo.lin.feature.message

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.databinding.ActivityNoticeDetailBinding

/** Notice text stays text: no HTML interpreter, JavaScript, bridge or token. */
class NoticeDetailActivity : BaseActivity<ActivityNoticeDetailBinding>() {
    override fun inflateBinding(inflater: LayoutInflater) = ActivityNoticeDetailBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        binding.backButton.setOnClickListener { finish() }
        binding.noticeTitle.text = intent.getStringExtra(EXTRA_TITLE).orEmpty()
            .ifBlank { getString(R.string.notice_detail_title) }
        val time = intent.getStringExtra(EXTRA_TIME).orEmpty()
        binding.noticeTime.text = time
        binding.noticeTime.visibility = if (time.isBlank()) View.GONE else View.VISIBLE
        binding.noticeContent.text = intent.getStringExtra(EXTRA_CONTENT).orEmpty()
    }

    companion object {
        private const val EXTRA_TITLE = "noticeTitle"
        private const val EXTRA_TIME = "noticeTime"
        private const val EXTRA_CONTENT = "noticeContent"

        fun start(context: Context, title: String, time: String, content: String) {
            context.startActivity(
                Intent(context, NoticeDetailActivity::class.java)
                    .putExtra(EXTRA_TITLE, title)
                    .putExtra(EXTRA_TIME, time)
                    .putExtra(EXTRA_CONTENT, content),
            )
        }
    }
}
