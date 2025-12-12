package logs

import (
	//"../../../vendor/go.uber.org/zap"
	//"../../../vendor/go.uber.org/zap/zapcore"
	"fmt"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"strings"
	"time"
)

var CLogger *zap.SugaredLogger

func InitCommonLogger() {
	// 自定义时间输出格式
	customTimEncoder := func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(fmt.Sprintf("%d-%02d-%02d %02d:%02d:%02d", t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second()))
	}

	// 自定义日志级别显示
	customLevelEncoder := func(level zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString("[" + level.CapitalString() + "]")
	}

	// 自定义文件：行号输出项
	customCallerEncoder := func(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
		callerPath := strings.Split(caller.FullPath(), "/")
		pathLen := len(callerPath)
		enc.AppendString("[" + callerPath[pathLen-4] + "][" + callerPath[pathLen-3] + "][" + callerPath[pathLen-1] + "]")
	}

	encoderConf := zapcore.EncoderConfig{
		CallerKey:      "caller_line", // 打印文件名和行数
		LevelKey:       "level_name",
		MessageKey:     "msg",
		TimeKey:        "ts",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeTime:     customTimEncoder,    // 自定义时间格式
		EncodeLevel:    customLevelEncoder,  // 小写编码器
		EncodeCaller:   customCallerEncoder, // 全路径编码器
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeName:     zapcore.FullNameEncoder,
	}

	// level大写染色编码器
	encoderConf.EncodeLevel = zapcore.CapitalColorLevelEncoder

	atom := zap.NewAtomicLevelAt(zap.InfoLevel)
	config := zap.Config{
		Level:            atom,                                        // 日志级别
		Development:      true,                                        // 开发模式，堆栈跟踪
		Encoding:         "json",                                      // 输出格式 console 或 json
		EncoderConfig:    encoderConf,                                 // 编码器配置
		OutputPaths:      []string{"stdout", "./nsmf_pdusession.log"}, // 日志写入文件的地址
		ErrorOutputPaths: []string{"stderr"},                          // 将系统内的error记录到文件的地址
	}

	// 构建日志
	Flogger, _ := config.Build()
	CLogger = Flogger.Sugar()
}

func GetCommonLogger() *zap.SugaredLogger {
	return CLogger
}

//func Debug(msg string, fields zap.Field) {
//	cLogger.Debug(msg, fields)
//}
//
//func Info(msg string, fields zap.Field) {
//	cLogger.Info(msg, fields)
//}
//
//func Warn(msg string, fields zap.Field) {
//	cLogger.Warn(msg, fields)
//}
//
//func Error(msg string, fields zap.Field) {
//	cLogger.Error(msg, fields)
//}
//func DPanic(msg string, fields zap.Field) {
//	cLogger.DPanic(msg, fields)
//}
//
//func Panic(msg string, fields zap.Field) {
//	cLogger.Panic(msg, fields)
//}
//func Fatal(msg string, fields zap.Field) {
//	cLogger.Fatal(msg, fields)
//}
