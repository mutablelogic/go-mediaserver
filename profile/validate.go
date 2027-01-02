package profile

import (
	"bytes"
	"encoding/json"
	"slices"
	"strconv"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	profile "github.com/mutablelogic/go-media/profile"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
)

////////////////////////////////////////////////////////////////////////////////
// GLOBALS

// codecProfile is an encoder's own option for its codec profile, which go-media sets with
// its name for it
const codecProfile = "profile"

////////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

// validate returns ErrBadParameter when this server's FFmpeg can't use the settings of a
// profile: it doesn't have the format or an encoder, one of them doesn't have an option,
// or the format can't have the codec
func validate(meta schema.ProfileMeta) error {
	var output profile.Output
	if err := convert(meta.Output, &output); err != nil {
		return invalid("output", err)
	} else if err := validateOutput(&output); err != nil {
		return invalid("output", err)
	}

	// Each stream's settings, and whether the format can have it
	var streams int
	stream := func(name string, p profile.Profile, err error) error {
		if err != nil {
			return invalid(name, err)
		} else if !output.Supports(p) {
			return gomedia.ErrBadParameter.Withf("%s: format %q can't have codec %q", name, output.Format, p.Codec().Name)
		}
		streams++
		return nil
	}
	if meta.Video != nil {
		p := new(profile.VideoProfile)
		if err := stream("video", p, validateVideo(meta.Video, p)); err != nil {
			return err
		}
	}
	if meta.Audio != nil {
		p := new(profile.AudioProfile)
		if err := stream("audio", p, validateAudio(meta.Audio, p)); err != nil {
			return err
		}
	}
	if meta.Subtitle != nil {
		p := new(profile.SubtitleProfile)
		if err := stream("subtitle", p, validateSubtitle(meta.Subtitle, p)); err != nil {
			return err
		}
	}
	if streams == 0 {
		return gomedia.ErrBadParameter.With("a profile needs video, audio or subtitles")
	}
	return nil
}

// validateOutput checks the format's options
func validateOutput(output *profile.Output) error {
	opts, err := options(output.Opts)
	if err != nil {
		return err
	}
	supported := profile.NewOutputFormat(output.Context()).Opts
	for name, value := range opts {
		i := slices.IndexFunc(supported, func(opt gomedia.Option) bool { return opt.Name == name })
		if i < 0 {
			return gomedia.ErrBadParameter.Withf("option %q is not supported by format %q", name, output.Format)
		} else if _, err := supported[i].Validate(value); err != nil {
			return err
		}
	}
	return nil
}

// validateVideo sets p to the settings, and checks its options, which may be those of each
// encoder, and that there's an encoder
func validateVideo(meta *gomedia.VideoProfile, p *profile.VideoProfile) error {
	if err := convert(meta, p); err != nil {
		return err
	}
	opts, err := options(p.Opts)
	if err != nil {
		return err
	}
	for name, value := range opts {
		group, ok := value.(map[string]any)
		if !ok {
			if name == codecProfile {
				name = profile.OptionVideoProfile
			}
			if err := p.Set(name, value); err != nil {
				return err
			}
			continue
		}
		for option, value := range group {
			if option == codecProfile {
				continue // SetFor doesn't have it
			} else if err := p.SetFor(name, option, value); err != nil {
				return gomedia.ErrBadParameter.Withf("%s: %w", name, err)
			}
		}
	}
	_, err = p.Encoders()
	return err
}

// validateAudio sets p to the settings, and checks its options
func validateAudio(meta *gomedia.AudioProfile, p *profile.AudioProfile) error {
	if err := convert(meta, p); err != nil {
		return err
	}
	opts, err := options(p.Opts)
	if err != nil {
		return err
	}
	for name, value := range opts {
		if name == codecProfile {
			name = profile.OptionAudioProfile
		}
		if err := p.Set(name, value); err != nil {
			return err
		}
	}
	return nil
}

// validateSubtitle sets p to the settings, and checks its options
func validateSubtitle(meta *gomedia.SubtitleProfile, p *profile.SubtitleProfile) error {
	if err := convert(meta, p); err != nil {
		return err
	}
	opts, err := options(p.Opts)
	if err != nil {
		return err
	}
	for name, value := range opts {
		if err := p.Set(name, value); err != nil {
			return err
		}
	}
	return nil
}

////////////////////////////////////////////////////////////////////////////////
// PRIVATE FUNCTIONS

// invalid returns an error of a part of a profile as ErrBadParameter, such as when there's
// no encoder, which is ErrNotFound
func invalid(name string, err error) error {
	return gomedia.ErrBadParameter.Withf("%s: %w", name, err)
}

// convert sets one of go-media's types which wraps FFmpeg's from the one which doesn't, as
// they have the same JSON
func convert(from, to any) error {
	data, err := json.Marshal(from)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, to)
}

// options returns options by their names. Numbers are int64, or float64 when they aren't
// whole.
func options(data json.RawMessage) (map[string]any, error) {
	if len(data) == 0 {
		return nil, nil
	}
	var result map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&result); err != nil {
		return nil, gomedia.ErrBadParameter.Withf("options: %w", err)
	}
	return result, numbers(result)
}

// numbers converts the numbers of options, and of those of each encoder
func numbers(opts map[string]any) error {
	for name, value := range opts {
		switch value := value.(type) {
		case json.Number:
			if i, err := strconv.ParseInt(value.String(), 10, 64); err == nil {
				opts[name] = i
			} else if f, err := value.Float64(); err == nil {
				opts[name] = f
			} else {
				return gomedia.ErrBadParameter.Withf("option %q: %w", name, err)
			}
		case map[string]any:
			if err := numbers(value); err != nil {
				return err
			}
		case nil:
			return gomedia.ErrBadParameter.Withf("option %q has no value", name)
		}
	}
	return nil
}
