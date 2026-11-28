package certification

import (
	"net/http"

	"github.com/iamport/go-iamport/internal/apipath"
	"github.com/iamport/go-iamport/util"
	"github.com/iamport/interface/gen_src/go/v1/certification"
)

const (
	URLCertification = "/certifications"
)

func GetCertifications(client *http.Client, apiDomain string, token string, params *certification.CertificationRequest) (*certification.CertificationResponse, error) {
	url, err := apipath.Append(apiDomain+URLCertification, params.GetImpUid())
	if err != nil {
		return nil, err
	}

	res, err := util.Call(client, token, url, util.GET)
	if err != nil {
		return nil, err
	}

	certificationRes := certification.CertificationResponse{}
	err = util.Unmarshaler.Unmarshal(res, &certificationRes)
	if err != nil {
		return nil, err
	}

	return &certificationRes, nil
}

func DeleteCertifications(client *http.Client, apiDomain string, token string, params *certification.CertificationRequest) (*certification.CertificationResponse, error) {
	url, err := apipath.Append(apiDomain+URLCertification, params.GetImpUid())
	if err != nil {
		return nil, err
	}

	res, err := util.Call(client, token, url, util.DELETE)
	if err != nil {
		return nil, err
	}

	certificationRes := certification.CertificationResponse{}
	err = util.Unmarshaler.Unmarshal(res, &certificationRes)
	if err != nil {
		return nil, err
	}

	return &certificationRes, nil
}
