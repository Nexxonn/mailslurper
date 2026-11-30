// Copyright 2013-2018 Adam Presley. All rights reserved
// Use of this source code is governed by the MIT license
// that can be found in the LICENSE file.

package authfactory

import (
	"github.com/nexxonn/mailslurper/pkg/auth/auth"
	"github.com/nexxonn/mailslurper/pkg/auth/authscheme"
	"github.com/nexxonn/mailslurper/pkg/auth/basicauth"
	"github.com/nexxonn/mailslurper/pkg/mailslurper"
)

/*
AuthFactory returns an Authorization Provider based on
the provided configuration
*/
type AuthFactory struct {
	Config *mailslurper.Configuration
}

/*
Get returns an auth provider
*/
func (f *AuthFactory) Get() auth.IAuthProvider {
	switch f.Config.AuthenticationScheme {
	case authscheme.BASIC:
		return &basicauth.BasicAuthProvider{
			CredentialMap:   f.Config.Credentials,
			PasswordService: &basicauth.PasswordService{},
		}

	default:
		return nil
	}
}
