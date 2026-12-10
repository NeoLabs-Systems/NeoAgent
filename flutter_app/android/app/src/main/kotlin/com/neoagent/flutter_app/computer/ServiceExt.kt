package com.neoagent.flutter_app.computer

import android.content.Context
import android.os.Handler
import android.os.Looper

internal fun Context.mainLooperHandler(): Handler = Handler(Looper.getMainLooper())
