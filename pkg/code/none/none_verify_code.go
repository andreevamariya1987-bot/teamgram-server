// Copyright 2022 Teamgram Authors
//  All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// Author: teamgramio (teamgram.io@gmail.com)
//
// KayzoGram: номера +999 / +888 из бота @kayzogram_bot — код приходит в бота.

package none

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/pkg/code/conf"
	"github.com/zeromicro/go-zero/core/logx"
)

var kayzoRe = regexp.MustCompile(`^(999|888)\d{8}$`)

// IsKayzoNumber — номер выдан ботом KayzoGram (+999 или +888)
func IsKayzoNumber(phone string) bool {
	return kayzoRe.MatchString(strings.TrimPrefix(strings.ReplaceAll(phone, " ", ""), "+"))
}

func kayzoURL() string {
	if u := os.Getenv("KAYZO_URL"); u != "" {
		return strings.TrimRight(u, "/")
	}
	return "https://kayzogram.vitekavelon.workers.dev"
}

func New(c *conf.SmsVerifyCodeConfig) *noneVerifyCode {
	return &noneVerifyCode{
		code: c,
	}
}

type noneVerifyCode struct {
	code *conf.SmsVerifyCodeConfig
}

func (m *noneVerifyCode) SendSmsVerifyCode(ctx context.Context, phoneNumber, code, codeHash string) (string, error) {
	if !IsKayzoNumber(phoneNumber) {
		return code, nil
	}
	num := strings.TrimPrefix(strings.ReplaceAll(phoneNumber, " ", ""), "+")
	body, _ := json.Marshal(map[string]string{"number": num, "code": code})
	cli := &http.Client{Timeout: 10 * time.Second}
	resp, err := cli.Post(kayzoURL()+"/api/teamgram/code", "application/json", bytes.NewReader(body))
	if err != nil {
		logx.Errorf("kayzo send code error: %v", err)
		return "", mtproto.ErrInternalServerError
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return "kg:" + code, nil
	case http.StatusNotFound, http.StatusForbidden:
		logx.Infof("kayzo number not found or banned: %s", num)
		return "", mtproto.ErrPhoneNumberInvalid
	case http.StatusTooManyRequests:
		return "", mtproto.ErrPhoneNumberFlood
	default:
		logx.Errorf("kayzo send code status: %d", resp.StatusCode)
		return "", mtproto.ErrInternalServerError
	}
}

func (m *noneVerifyCode) VerifySmsCode(ctx context.Context, codeHash, code, extraData string) error {
	if strings.HasPrefix(extraData, "kg:") {
		if code == strings.TrimPrefix(extraData, "kg:") {
			return nil
		}
		return mtproto.ErrPhoneCodeInvalid
	}
	if code == "12345" || (extraData != "" && code == extraData) {
		return nil
	}
	return mtproto.ErrPhoneCodeInvalid
}
