package domains_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccEmailAccountResource(t *testing.T) {
	domain := acctest.GetTestDomain(t)

	mailbox := tfacctest.RandomWithPrefix("tf-acc")

	vars := func(password string, quota, limit int) config.Variables {
		return config.Variables{
			"domain":   config.StringVariable(domain),
			"username": config.StringVariable(mailbox),
			"password": config.StringVariable(password),
			"quota":    config.IntegerVariable(quota),
			"limit":    config.IntegerVariable(limit),
		}
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{
			{
				ConfigFile:      config.StaticFile("testdata/resources/mxroute_email_account.tf"),
				ConfigVariables: vars("Init1Pass!", 1024, 500),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_email_account.test", "domain", domain),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "username", mailbox),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "quota", "1024"),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "limit", "500"),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "email", mailbox+"@"+domain),
				),
			},
			{
				ConfigFile:      config.StaticFile("testdata/resources/mxroute_email_account.tf"),
				ConfigVariables: vars("Updat3dPass!", 2048, 1000),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_email_account.test", "quota", "2048"),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "limit", "1000"),
				),
			},
			{
				ConfigFile:                           config.StaticFile("testdata/resources/mxroute_email_account.tf"),
				ConfigVariables:                      vars("Updat3dPass!", 2048, 1000),
				ResourceName:                         "mxroute_email_account.test",
				ImportState:                          true,
				ImportStateId:                        domain + "/" + mailbox,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "email",
				ImportStateVerifyIgnore:              []string{"password"},
			},
		},
	})
}
