package main

import (
	"flag"
	"os"
	"time"

	"freefrom.space/nobot/cmd/ogen/bs"
	"freefrom.space/nobot/cmd/ogen/defs/vp"
	"github.com/ogen-go/ogen"
	ogengen "github.com/ogen-go/ogen/gen"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339Nano,
	})

	flag.Bool("h", false, "show help")
	_ = flag.Bool("o", false, "gen openapi spec")
	genOSC := flag.Bool("s", false, "gen ogen server side code")
	flag.Parse()
	svc := flag.Arg(0)

	if svc == "" {
		flag.CommandLine.Usage()
		return
	}

	var spec *ogen.Spec
	var targetBaseDir string
	var targetDefDir string

	log.Info().Str("service", svc).Msg("begin generate code")
	switch svc {
	case "vp":
		spec = vp.CreateSpec()
		targetBaseDir = "./ogent/vp/"
		targetDefDir = "./ogent/web/"
	default:
		log.Warn().Str("service", svc).Msg("unknown service")
	}

	var oc = bs.OgenConfig{
		TargetSrcDir: targetBaseDir,
		TargetDefDir: targetDefDir,
	}
	bs.WriteSpec(oc.OpenAPIFilePath(), spec)

	if *genOSC {
		generator, err := ogengen.NewGenerator(spec, ogengen.Options{
			NoClient: true,
		})
		if err != nil {
			log.Fatal().Err(err).Msg("generate ogen code failed")
		}
		log.Trace().Msg("generating ogen server side source code from spec")
		err = generator.WriteSource(&bs.FormatFS{
			Root:   oc.SrcDir(),
			Format: false,
		}, oc.OgenPkg())
		if err != nil {
			log.Fatal().Err(err).Msg("write source failed")
		}
		log.Info().Msg("generate ogen server side code by openapi spec ok")
	}
}
