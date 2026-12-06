package serienstream

import (
	"fmt"

	"mfg-dl/internal/request"
	"mfg-dl/internal/sites/model"
	"mfg-dl/internal/util"

	"slices"
)

func (service *Serienstream) Download(stream model.Stream) (err error) {
	if !slices.Contains(Hoster, stream.Hoster) {
		return fmt.Errorf("unsupported hoster %q (supported: %v)", stream.Hoster, Hoster)
	}

	location, err := request.Redirect(nil, stream.Url)
	if err != nil {
		return fmt.Errorf("failed to resolve redirect: %w", err)
	}

	output := util.BuildOutputPath(stream)

	switch stream.Hoster {
	case "VOE":
		return service.voe.BaseDownload(location, output)
	default:
		return fmt.Errorf("unsupported hoster %q", stream.Hoster)
	}
}
