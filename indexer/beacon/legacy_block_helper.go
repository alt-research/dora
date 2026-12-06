package beacon

import (
	"errors"
	"fmt"

	"github.com/attestantio/go-eth2-client/spec"
	"github.com/attestantio/go-eth2-client/spec/altair"
	"github.com/attestantio/go-eth2-client/spec/bellatrix"
	"github.com/attestantio/go-eth2-client/spec/capella"
	"github.com/attestantio/go-eth2-client/spec/deneb"
	"github.com/attestantio/go-eth2-client/spec/electra"
	"github.com/attestantio/go-eth2-client/spec/gloas"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/dora/utils"
	dynssz "github.com/pk910/dynamic-ssz"
)

const fallbackJSONFlag uint64 = 0x10000000

func MarshalVersionedSignedBeaconBlockSSZ(dynSsz *dynssz.DynSsz, block *spec.VersionedSignedBeaconBlock, compress bool, forceSSZ bool) (version uint64, ssz []byte, err error) {
	if len(block.SourceJSON) > 0 {
		if forceSSZ {
			return 0, nil, errors.New("source block was decoded from JSON using a different late-fork SSZ layout")
		}
		version, ssz, err = MarshalVersionedSignedBeaconBlockJson(block)
	} else if utils.Config.KillSwitch.DisableSSZEncoding && !forceSSZ {
		// SSZ encoding disabled, use json instead
		version, ssz, err = MarshalVersionedSignedBeaconBlockJson(block)
	} else {
		// SSZ encoding
		switch block.Version {
		case spec.DataVersionPhase0:
			version = uint64(block.Version)
			ssz, err = dynSsz.MarshalSSZ(block.Phase0)
		case spec.DataVersionAltair:
			version = uint64(block.Version)
			ssz, err = dynSsz.MarshalSSZ(block.Altair)
		case spec.DataVersionBellatrix:
			version = uint64(block.Version)
			ssz, err = dynSsz.MarshalSSZ(block.Bellatrix)
		case spec.DataVersionCapella:
			version = uint64(block.Version)
			ssz, err = dynSsz.MarshalSSZ(block.Capella)
		case spec.DataVersionDeneb:
			version = uint64(block.Version)
			ssz, err = dynSsz.MarshalSSZ(block.Deneb)
		case spec.DataVersionElectra:
			version = uint64(block.Version)
			ssz, err = dynSsz.MarshalSSZ(block.Electra)
		case spec.DataVersionFulu:
			version = uint64(block.Version)
			ssz, err = dynSsz.MarshalSSZ(block.Fulu)
		case spec.DataVersionGloas:
			version = uint64(block.Version)
			ssz, err = dynSsz.MarshalSSZ(block.Gloas)
		case spec.DataVersionHeze:
			version = uint64(block.Version)
			ssz, err = dynSsz.MarshalSSZ(block.Heze)
		default:
			err = fmt.Errorf("unknown block version")
		}
	}

	if compress {
		ssz = compressBytes(ssz)
		version |= compressionFlag
	}

	return
}

// UnmarshalVersionedSignedBeaconBlockSSZ unmarshals a versioned signed beacon block using SSZ encoding.

func UnmarshalVersionedSignedBeaconBlockSSZ(dynSsz *dynssz.DynSsz, version uint64, ssz []byte) (*spec.VersionedSignedBeaconBlock, error) {
	if (version & compressionFlag) != 0 {
		// decompress
		if d, err := decompressBytes(ssz); err != nil {
			return nil, fmt.Errorf("failed to decompress: %v", err)
		} else {
			ssz = d
			version &= ^compressionFlag
		}
	}

	if (version & jsonVersionFlag) != 0 {
		block, err := unmarshalVersionedSignedBeaconBlockJson(version&^fallbackJSONFlag, ssz)
		if err == nil && version&fallbackJSONFlag != 0 {
			block.SourceJSON = ssz
		}
		return block, err
	}

	// SSZ encoding
	block := &spec.VersionedSignedBeaconBlock{
		Version: spec.DataVersion(version),
	}

	switch block.Version {
	case spec.DataVersionPhase0:
		block.Phase0 = &phase0.SignedBeaconBlock{}
		if err := dynSsz.UnmarshalSSZ(block.Phase0, ssz); err != nil {
			return nil, fmt.Errorf("failed to decode phase0 signed beacon block: %v", err)
		}
	case spec.DataVersionAltair:
		block.Altair = &altair.SignedBeaconBlock{}
		if err := dynSsz.UnmarshalSSZ(block.Altair, ssz); err != nil {
			return nil, fmt.Errorf("failed to decode altair signed beacon block: %v", err)
		}
	case spec.DataVersionBellatrix:
		block.Bellatrix = &bellatrix.SignedBeaconBlock{}
		if err := dynSsz.UnmarshalSSZ(block.Bellatrix, ssz); err != nil {
			return nil, fmt.Errorf("failed to decode bellatrix signed beacon block: %v", err)
		}
	case spec.DataVersionCapella:
		block.Capella = &capella.SignedBeaconBlock{}
		if err := dynSsz.UnmarshalSSZ(block.Capella, ssz); err != nil {
			return nil, fmt.Errorf("failed to decode capella signed beacon block: %v", err)
		}
	case spec.DataVersionDeneb:
		block.Deneb = &deneb.SignedBeaconBlock{}
		if err := dynSsz.UnmarshalSSZ(block.Deneb, ssz); err != nil {
			return nil, fmt.Errorf("failed to decode deneb signed beacon block: %v", err)
		}
	case spec.DataVersionElectra:
		block.Electra = &electra.SignedBeaconBlock{}
		if err := dynSsz.UnmarshalSSZ(block.Electra, ssz); err != nil {
			return nil, fmt.Errorf("failed to decode electra signed beacon block: %v", err)
		}
	case spec.DataVersionFulu:
		block.Fulu = &electra.SignedBeaconBlock{}
		if err := dynSsz.UnmarshalSSZ(block.Fulu, ssz); err != nil {
			return nil, fmt.Errorf("failed to decode fulu signed beacon block: %v", err)
		}
	case spec.DataVersionGloas:
		block.Gloas = &gloas.SignedBeaconBlock{}
		if err := dynSsz.UnmarshalSSZ(block.Gloas, ssz); err != nil {
			return nil, fmt.Errorf("failed to decode gloas signed beacon block: %v", err)
		}
	case spec.DataVersionHeze:
		block.Heze = &gloas.SignedBeaconBlockHeze{}
		if err := dynSsz.UnmarshalSSZ(block.Heze, ssz); err != nil {
			return nil, fmt.Errorf("failed to decode heze signed beacon block: %v", err)
		}
	default:
		return nil, fmt.Errorf("unknown block version")
	}
	return block, nil
}

// MarshalVersionedSignedBeaconBlockJson marshals a versioned signed beacon block using JSON encoding.

func MarshalVersionedSignedBeaconBlockJson(block *spec.VersionedSignedBeaconBlock) (version uint64, jsonRes []byte, err error) {
	if len(block.SourceJSON) > 0 {
		return uint64(block.Version) | jsonVersionFlag | fallbackJSONFlag, block.SourceJSON, nil
	}
	switch block.Version {
	case spec.DataVersionPhase0:
		version = uint64(block.Version)
		jsonRes, err = block.Phase0.MarshalJSON()
	case spec.DataVersionAltair:
		version = uint64(block.Version)
		jsonRes, err = block.Altair.MarshalJSON()
	case spec.DataVersionBellatrix:
		version = uint64(block.Version)
		jsonRes, err = block.Bellatrix.MarshalJSON()
	case spec.DataVersionCapella:
		version = uint64(block.Version)
		jsonRes, err = block.Capella.MarshalJSON()
	case spec.DataVersionDeneb:
		version = uint64(block.Version)
		jsonRes, err = block.Deneb.MarshalJSON()
	case spec.DataVersionElectra:
		version = uint64(block.Version)
		jsonRes, err = block.Electra.MarshalJSON()
	case spec.DataVersionFulu:
		version = uint64(block.Version)
		jsonRes, err = block.Fulu.MarshalJSON()
	case spec.DataVersionGloas:
		version = uint64(block.Version)
		jsonRes, err = block.Gloas.MarshalJSON()
	case spec.DataVersionHeze:
		version = uint64(block.Version)
		jsonRes, err = block.Heze.MarshalJSON()
	default:
		err = fmt.Errorf("unknown block version")
	}

	version |= jsonVersionFlag

	return
}

// unmarshalVersionedSignedBeaconBlockJson unmarshals a versioned signed beacon block using JSON encoding.

func unmarshalVersionedSignedBeaconBlockJson(version uint64, ssz []byte) (*spec.VersionedSignedBeaconBlock, error) {
	if version&jsonVersionFlag == 0 {
		return nil, fmt.Errorf("no json encoding")
	}
	block := &spec.VersionedSignedBeaconBlock{
		Version: spec.DataVersion(version - jsonVersionFlag),
	}
	switch block.Version {
	case spec.DataVersionPhase0:
		block.Phase0 = &phase0.SignedBeaconBlock{}
		if err := block.Phase0.UnmarshalJSON(ssz); err != nil {
			return nil, fmt.Errorf("failed to decode phase0 signed beacon block: %v", err)
		}
	case spec.DataVersionAltair:
		block.Altair = &altair.SignedBeaconBlock{}
		if err := block.Altair.UnmarshalJSON(ssz); err != nil {
			return nil, fmt.Errorf("failed to decode altair signed beacon block: %v", err)
		}
	case spec.DataVersionBellatrix:
		block.Bellatrix = &bellatrix.SignedBeaconBlock{}
		if err := block.Bellatrix.UnmarshalJSON(ssz); err != nil {
			return nil, fmt.Errorf("failed to decode bellatrix signed beacon block: %v", err)
		}
	case spec.DataVersionCapella:
		block.Capella = &capella.SignedBeaconBlock{}
		if err := block.Capella.UnmarshalJSON(ssz); err != nil {
			return nil, fmt.Errorf("failed to decode capella signed beacon block: %v", err)
		}
	case spec.DataVersionDeneb:
		block.Deneb = &deneb.SignedBeaconBlock{}
		if err := block.Deneb.UnmarshalJSON(ssz); err != nil {
			return nil, fmt.Errorf("failed to decode deneb signed beacon block: %v", err)
		}
	case spec.DataVersionElectra:
		block.Electra = &electra.SignedBeaconBlock{}
		if err := block.Electra.UnmarshalJSON(ssz); err != nil {
			return nil, fmt.Errorf("failed to decode electra signed beacon block: %v", err)
		}
	case spec.DataVersionFulu:
		block.Fulu = &electra.SignedBeaconBlock{}
		if err := block.Fulu.UnmarshalJSON(ssz); err != nil {
			return nil, fmt.Errorf("failed to decode fulu signed beacon block: %v", err)
		}
	case spec.DataVersionGloas:
		block.Gloas = &gloas.SignedBeaconBlock{}
		if err := block.Gloas.UnmarshalJSON(ssz); err != nil {
			return nil, fmt.Errorf("failed to decode gloas signed beacon block: %v", err)
		}
	case spec.DataVersionHeze:
		block.Heze = &gloas.SignedBeaconBlockHeze{}
		if err := block.Heze.UnmarshalJSON(ssz); err != nil {
			return nil, fmt.Errorf("failed to decode heze signed beacon block: %v", err)
		}
	default:
		return nil, fmt.Errorf("unknown block version")
	}
	return block, nil
}

// getStateRandaoMixes returns the RANDAO mixes from a versioned beacon state.
