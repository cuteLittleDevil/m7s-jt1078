package pkg

import (
	"testing"

	"github.com/cuteLittleDevil/go-jt808/protocol/jt1078"
	"m7s.live/v5/pkg/codec"
)

func TestVideoCodecCtxForPTH265WhenNil(t *testing.T) {
	ctx := videoCodecCtxForPT(jt1078.PTH265, nil)
	if _, ok := ctx.(*codec.H265Ctx); !ok {
		t.Fatalf("PTH265 with nil current => %T, want *codec.H265Ctx", ctx)
	}
}

func TestVideoCodecCtxForPTH264WhenNil(t *testing.T) {
	ctx := videoCodecCtxForPT(jt1078.PTH264, nil)
	if _, ok := ctx.(*codec.H264Ctx); !ok {
		t.Fatalf("PTH264 with nil current => %T, want *codec.H264Ctx", ctx)
	}
}

func TestVideoCodecCtxForPTSwitchesH264ToH265(t *testing.T) {
	ctx := videoCodecCtxForPT(jt1078.PTH265, &codec.H264Ctx{})
	if _, ok := ctx.(*codec.H265Ctx); !ok {
		t.Fatalf("switch to H265 => %T, want *codec.H265Ctx", ctx)
	}
}

func TestVideoCodecCtxForPTKeepsMatchingH265(t *testing.T) {
	cur := &codec.H265Ctx{}
	ctx := videoCodecCtxForPT(jt1078.PTH265, cur)
	if ctx != cur {
		t.Fatal("matching H265Ctx should be reused")
	}
}
