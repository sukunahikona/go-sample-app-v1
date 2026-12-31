// Package user はユーザーの保存先（Cognito のユーザープールと DB）を扱う。
package user

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	model "go-sample-app-v1/models/user"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	cip "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
)

type Cognito struct {
	client *cip.Client
	poolID string
}

// NewCognito は ECS のタスクロールの権限で Cognito を呼び出す。
func NewCognito(ctx context.Context, region, poolID string) (*Cognito, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(region))
	if err != nil {
		return nil, fmt.Errorf("load AWS config: %w", err)
	}
	return &Cognito{client: cip.NewFromConfig(cfg), poolID: poolID}, nil
}

// List はユーザープールのユーザーを返す。ロールは DB にあるので、ここでは設定しない。
func (c *Cognito) List(ctx context.Context) ([]model.Account, error) {
	sysadmins := map[string]bool{}
	groupPages := cip.NewListUsersInGroupPaginator(c.client, &cip.ListUsersInGroupInput{
		UserPoolId: &c.poolID,
		GroupName:  aws.String(model.GroupSysadmin),
	})
	for groupPages.HasMorePages() {
		page, err := groupPages.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, u := range page.Users {
			sysadmins[aws.ToString(u.Username)] = true
		}
	}

	var accounts []model.Account
	pages := cip.NewListUsersPaginator(c.client, &cip.ListUsersInput{UserPoolId: &c.poolID})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, u := range page.Users {
			account := toAccount(u)
			account.Sysadmin = sysadmins[aws.ToString(u.Username)]
			accounts = append(accounts, account)
		}
	}
	return accounts, nil
}

// subPattern は Cognito の sub（UUID）の形。検索の条件に、ほかの文字が入らないようにする。
var subPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Find は sub が一致するユーザーを返す。
func (c *Cognito) Find(ctx context.Context, sub string) (model.Account, error) {
	if !subPattern.MatchString(sub) {
		return model.Account{}, model.ErrNotFound
	}
	out, err := c.client.ListUsers(ctx, &cip.ListUsersInput{
		UserPoolId: &c.poolID,
		Filter:     aws.String(fmt.Sprintf("sub = %q", sub)),
	})
	if err != nil {
		return model.Account{}, err
	}
	if len(out.Users) == 0 {
		return model.Account{}, model.ErrNotFound
	}
	return toAccount(out.Users[0]), nil
}

func toAccount(u types.UserType) model.Account {
	return model.Account{
		Sub:         attribute(u.Attributes, "sub"),
		Email:       attribute(u.Attributes, "email"),
		Status:      string(u.UserStatus),
		Enabled:     u.Enabled,
		CreatedTime: aws.ToTime(u.UserCreateDate),
	}
}

func attribute(attributes []types.AttributeType, name string) string {
	for _, a := range attributes {
		if aws.ToString(a.Name) == name {
			return aws.ToString(a.Value)
		}
	}
	return ""
}

// Create はユーザーを追加して、ユーザー識別子（sub）を返す。
func (c *Cognito) Create(ctx context.Context, email string) (string, error) {
	out, err := c.client.AdminCreateUser(ctx, &cip.AdminCreateUserInput{
		UserPoolId: &c.poolID,
		Username:   &email,
		UserAttributes: []types.AttributeType{
			{Name: aws.String("email"), Value: &email},
			{Name: aws.String("email_verified"), Value: aws.String("true")},
		},
		DesiredDeliveryMediums: []types.DeliveryMediumType{types.DeliveryMediumTypeEmail},
	})
	var exists *types.UsernameExistsException
	if errors.As(err, &exists) {
		return "", model.ErrExists
	}
	if err != nil {
		return "", err
	}
	sub := attribute(out.User.Attributes, "sub")
	if sub == "" {
		return "", errors.New("the created user has no sub")
	}
	return sub, nil
}

// Unavailable はログインを省略している場合の実装。
type Unavailable struct{}

func (Unavailable) List(context.Context) ([]model.Account, error) { return nil, model.ErrUnavailable }

func (Unavailable) Find(context.Context, string) (model.Account, error) {
	return model.Account{}, model.ErrUnavailable
}

func (Unavailable) Create(context.Context, string) (string, error) {
	return "", model.ErrUnavailable
}
