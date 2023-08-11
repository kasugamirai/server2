package bs

import (
	"encoding/json"
	"github.com/samber/lo"
	"go/format"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/ogen-go/ogen"
	"github.com/rs/zerolog/log"
)

const (
	MEDIA_TYPE_MULTIPART_FORM_DATA = "multipart/form-data"
	MEDIA_TYPE_OCTET_STREAM        = "application/octet-stream"
	MEDIA_TYPE_PNG                 = "image/png"
	MEDIA_TYPE_JPEG                = "image/jpeg"
)

func QS(s string) string {
	return `"` + s + `"`
}

func JS(s string) json.RawMessage {
	return json.RawMessage(`"` + s + `"`)
}

func SetExample(s *ogen.Schema, example ogen.ExampleValue) *ogen.Schema {
	s.Example = example
	return s
}

func SetExampleP(p *ogen.Parameter, example ogen.ExampleValue) *ogen.Parameter {
	p.Example = example
	return p
}

func StatusCode(code int) string {
	// /usr/local/go/src/net/http/status.go
	// 检查是否为有效的http status code
	if http.StatusText(code) == "" {
		log.Fatal().Int("code", code).Msg("invalid http code")
	}
	return strconv.Itoa(code)
}

func WriteSpec(openapiSpec string, spec *ogen.Spec) *ogen.Spec {
	text, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		log.Fatal().Err(err).Msg("marshal to json failed")
	}
	log.Trace().Msg("marshal to json ok")

	err = os.WriteFile(openapiSpec, text, 0644)
	if err != nil {
		log.Fatal().Err(err).Msg("write to file failed")
	}
	log.Trace().
		Str("file", openapiSpec).
		Msg("write json to file ok.")
	return spec
}

func RefParameter(s *ogen.Spec, n string) *ogen.Parameter {
	if s.Components != nil && s.Components.Parameters != nil {
		if p, ok := s.Components.Parameters[n]; ok {
			return ogen.NewNamedParameter(n, p).AsLocalRef()
		}
	}
	return nil
}

type FormatFS struct {
	Root   string
	Format bool
}

func (f *FormatFS) WriteFile(name string, content []byte) (err error) {
	var buf []byte
	if f.Format {
		buf, err = format.Source(content)
		if err != nil {
			return
		}
	} else {
		buf = content
	}
	return os.WriteFile(filepath.Join(f.Root, name), buf, 0600)
}

type OgenConfig struct {
	TargetBaseDir string
}

func (oc *OgenConfig) OpenAPIFilePath() string {
	return filepath.Join(oc.TargetBaseDir, "web", "openapi.json")
}

func (oc *OgenConfig) SrcDir() string {
	//return oc.TargetBaseDir + "ogent/"
	return oc.TargetBaseDir
}

func (oc *OgenConfig) OgenPkg() string {
	return "ogent"
}

func SetOperationSecurity(s *ogen.Spec, publicOps map[string]bool) {

	s.Components.SecuritySchemes = make(map[string]*ogen.SecurityScheme)
	s.Components.SecuritySchemes["SecurityScheme"] = &ogen.SecurityScheme{
		Type:         "http",
		Description:  "simple jwt",
		Scheme:       "bearer",
		BearerFormat: "JWT",
	}

	s.Components.SecuritySchemes["basic"] = &ogen.SecurityScheme{
		Type:        "http",
		Description: "http basic",
		Scheme:      "basic",
	}

	securityRequirements := map[string][]string{
		"SecurityScheme": {},
	}

	for p, path := range s.Paths {
		for _, operation := range allOperations(path) {
			if publicOps[operation.OperationID] {
				log.Info().
					Str("op", operation.OperationID).
					Str("path", p).
					Str("summary", path.Summary).
					Msg("public operation enabled:")
			} else {
				operation.Security = append(operation.Security, securityRequirements)
			}
		}
	}
}

func allOperations(p *ogen.PathItem) []*ogen.Operation {
	return lo.Filter([]*ogen.Operation{
		p.Get, p.Put, p.Post, p.Delete,
		p.Patch, p.Options, p.Head, p.Trace,
	}, func(op *ogen.Operation, _ int) bool {
		return op != nil
	})
}
