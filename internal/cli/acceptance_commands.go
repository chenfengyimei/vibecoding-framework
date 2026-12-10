package cli

import (
	"flag"
	"io"

	"github.com/chenfengyimei/vibecoding-framework/internal/acceptance"
)

func cmdAcceptance(opts options, args []string, stdout, stderr io.Writer) int {
	f := flag.NewFlagSet("acceptance", flag.ContinueOnError)
	suite := f.String("suite", "all", "套件 smoke|git|tasks|upgrade|behavior|all")
	record := f.Bool("record", false, "落盘证据包")
	if err := f.Parse(args); err != nil {
		return emit(stdout, stderr, opts, Result{Command: "acceptance", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}
	rep, err := acceptance.Run(projectRoot(opts), *suite, *record)
	if err != nil {
		return emit(stdout, stderr, opts, Result{Command: "acceptance", ErrorCode: ExitUsage, Message: err.Error()}, ExitUsage)
	}
	code := ExitOK
	if !rep.OK {
		code = 9
	}
	return emit(stdout, stderr, opts, Result{
		OK: rep.OK, Command: "acceptance", ErrorCode: code, Details: toMap(rep),
		NextAction: "MANUAL 项需人工取证判定；自动化通过不等于行为验收通过。",
	}, code)
}
