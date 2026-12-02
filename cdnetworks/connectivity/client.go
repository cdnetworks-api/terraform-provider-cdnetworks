package connectivity

import (
	cdn "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/cdn/domain"
	"github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/certificateapplication"
	iamCgManage "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/cgmanage"
	"github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/common"
	monitorRule "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/monitor/rule"
	policy "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/policy"
	"github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/securitypolicy"
	"github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/ssl/certificate"
	userManage "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/usermanage"
	waapAiCrawler "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/ai_crawler"
	waapBot "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/bot"
	waapBotSceneWhitelist "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/bot-scene-whitelist"
	waapCustomizerule "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/customizerule"
	waapDDoSProtection "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/ddosprotection"
	waapDomain "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/domain"
	waapPreDeploy "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/predeploy"
	waapRatelimit "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/ratelimit"
	waapRatelimitV2 "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/ratelimitv2"
	waapShareCustomizeBot "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/share-customizebot"
	waapShareCustomizerule "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/share-customizerule"
	waapShareWhitelist "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/share-whitelist"
	waapWAF "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/waf"
	waapWhitelist "github.com/cdnetworks-api/cdnetworks-sdk-go/cdnetworks/waap/whitelist"
)

type CdnetworksClient struct {
	Credential  *common.Credential
	HttpProfile *common.HttpProfile

	cdnConn                       *cdn.Client
	sslCertificateConn            *certificate.Client
	sslCertificateApplicationConn *certificateapplication.Client
	waapWhitelistConn             *waapWhitelist.Client
	waapCustomizeruleConn         *waapCustomizerule.Client
	waapRatelimitConn             *waapRatelimit.Client
	waapRatelimitV2Conn           *waapRatelimitV2.Client
	waapDomainConn                *waapDomain.Client
	waapShareWhitelistConn        *waapShareWhitelist.Client
	waapShareCustomizeruleConn    *waapShareCustomizerule.Client
	monitorRuleConn               *monitorRule.Client
	iamCgManageConn               *iamCgManage.Client
	policyConn                    *policy.Client
	userManageConn                *userManage.Client
	waapWAFConn                   *waapWAF.Client
	waapAiCrawlerConn             *waapAiCrawler.Client
	waapBotConn                   *waapBot.Client
	waapDDoSProtectionConn        *waapDDoSProtection.Client
	waapPreDeployConn             *waapPreDeploy.Client
	securityPolicyConn            *securitypolicy.Client
	waapBotSceneWhitelistConn     *waapBotSceneWhitelist.Client
	waapShareCustomizeBotConn     *waapShareCustomizeBot.Client
}

func (me *CdnetworksClient) UseCdnClient() *cdn.Client {
	if me.cdnConn != nil {
		return me.cdnConn
	}

	me.cdnConn, _ = cdn.NewClient(me.Credential, me.HttpProfile)

	return me.cdnConn
}

func (me *CdnetworksClient) UseSslCertificateClient() *certificate.Client {
	if me.sslCertificateConn != nil {
		return me.sslCertificateConn
	}

	me.sslCertificateConn, _ = certificate.NewClient(me.Credential, me.HttpProfile)

	return me.sslCertificateConn
}

func (me *CdnetworksClient) UseSslCertificateApplicationClient() *certificateapplication.Client {
	if me.sslCertificateApplicationConn != nil {
		return me.sslCertificateApplicationConn
	}

	me.sslCertificateApplicationConn, _ = certificateapplication.NewClient(me.Credential, me.HttpProfile)

	return me.sslCertificateApplicationConn
}

func (me *CdnetworksClient) UseWaapWhitelistClient() *waapWhitelist.Client {
	if me.waapWhitelistConn != nil {
		return me.waapWhitelistConn
	}

	me.waapWhitelistConn, _ = waapWhitelist.NewClient(me.Credential, me.HttpProfile)

	return me.waapWhitelistConn
}

func (me *CdnetworksClient) UseWaapCustomizeruleClient() *waapCustomizerule.Client {
	if me.waapCustomizeruleConn != nil {
		return me.waapCustomizeruleConn
	}

	me.waapCustomizeruleConn, _ = waapCustomizerule.NewClient(me.Credential, me.HttpProfile)

	return me.waapCustomizeruleConn
}

func (me *CdnetworksClient) UseWaapRatelimitClient() *waapRatelimit.Client {
	if me.waapRatelimitConn != nil {
		return me.waapRatelimitConn
	}

	me.waapRatelimitConn, _ = waapRatelimit.NewClient(me.Credential, me.HttpProfile)

	return me.waapRatelimitConn
}

func (me *CdnetworksClient) UseWaapRatelimitV2Client() *waapRatelimitV2.Client {
	if me.waapRatelimitV2Conn != nil {
		return me.waapRatelimitV2Conn
	}

	me.waapRatelimitV2Conn, _ = waapRatelimitV2.NewClient(me.Credential, me.HttpProfile)

	return me.waapRatelimitV2Conn
}

func (me *CdnetworksClient) UseWaapDomainClient() *waapDomain.Client {
	if me.waapDomainConn != nil {
		return me.waapDomainConn
	}

	me.waapDomainConn, _ = waapDomain.NewClient(me.Credential, me.HttpProfile)

	return me.waapDomainConn
}

func (me *CdnetworksClient) UseWaapShareWhitelistClient() *waapShareWhitelist.Client {
	if me.waapShareWhitelistConn != nil {
		return me.waapShareWhitelistConn
	}

	me.waapShareWhitelistConn, _ = waapShareWhitelist.NewClient(me.Credential, me.HttpProfile)

	return me.waapShareWhitelistConn
}

func (me *CdnetworksClient) UseWaapShareCustomizeruleClient() *waapShareCustomizerule.Client {
	if me.waapShareCustomizeruleConn != nil {
		return me.waapShareCustomizeruleConn
	}

	me.waapShareCustomizeruleConn, _ = waapShareCustomizerule.NewClient(me.Credential, me.HttpProfile)

	return me.waapShareCustomizeruleConn
}

func (me *CdnetworksClient) UseWaapPreDeployClient() *waapPreDeploy.Client {
	if me.waapPreDeployConn != nil {
		return me.waapPreDeployConn
	}

	me.waapPreDeployConn, _ = waapPreDeploy.NewClient(me.Credential, me.HttpProfile)

	return me.waapPreDeployConn
}

func (me *CdnetworksClient) UseWaapWAFClient() *waapWAF.Client {
	if me.waapWAFConn != nil {
		return me.waapWAFConn
	}

	me.waapWAFConn, _ = waapWAF.NewClient(me.Credential, me.HttpProfile)

	return me.waapWAFConn
}

func (me *CdnetworksClient) UseWaapDDoSProtectionClient() *waapDDoSProtection.Client {
	if me.waapDDoSProtectionConn != nil {
		return me.waapDDoSProtectionConn
	}

	me.waapDDoSProtectionConn, _ = waapDDoSProtection.NewClient(me.Credential, me.HttpProfile)

	return me.waapDDoSProtectionConn
}

func (me *CdnetworksClient) UseSecurityPolicyClient() *securitypolicy.Client {
	if me.securityPolicyConn != nil {
		return me.securityPolicyConn
	}

	me.securityPolicyConn, _ = securitypolicy.NewClient(me.Credential, me.HttpProfile)

	return me.securityPolicyConn
}

func (me *CdnetworksClient) UseWaapBotSceneWhiteListClient() *waapBotSceneWhitelist.Client {
	if me.waapBotSceneWhitelistConn != nil {
		return me.waapBotSceneWhitelistConn
	}

	me.waapBotSceneWhitelistConn, _ = waapBotSceneWhitelist.NewClient(me.Credential, me.HttpProfile)

	return me.waapBotSceneWhitelistConn
}

func (me *CdnetworksClient) UseWaapShareCustomizeBotClient() *waapShareCustomizeBot.Client {
	if me.waapShareCustomizeBotConn != nil {
		return me.waapShareCustomizeBotConn
	}

	me.waapShareCustomizeBotConn, _ = waapShareCustomizeBot.NewClient(me.Credential, me.HttpProfile)

	return me.waapShareCustomizeBotConn
}

func (me *CdnetworksClient) UseWaapAiCrawlerClient() *waapAiCrawler.Client {
	if me.waapAiCrawlerConn != nil {
		return me.waapAiCrawlerConn
	}

	me.waapAiCrawlerConn, _ = waapAiCrawler.NewClient(me.Credential, me.HttpProfile)

	return me.waapAiCrawlerConn
}

func (me *CdnetworksClient) UseWaapBotClient() *waapBot.Client {
	if me.waapBotConn != nil {
		return me.waapBotConn
	}

	me.waapBotConn, _ = waapBot.NewClient(me.Credential, me.HttpProfile)

	return me.waapBotConn
}

func (me *CdnetworksClient) UseMonitorRuleClient() *monitorRule.Client {
	if me.monitorRuleConn != nil {
		return me.monitorRuleConn
	}

	me.monitorRuleConn, _ = monitorRule.NewClient(me.Credential, me.HttpProfile)

	return me.monitorRuleConn
}
func (me *CdnetworksClient) UseIamCgManageClient() *iamCgManage.Client {
	if me.iamCgManageConn != nil {
		return me.iamCgManageConn
	}

	me.iamCgManageConn, _ = iamCgManage.NewClient(me.Credential, me.HttpProfile)

	return me.iamCgManageConn
}

func (me *CdnetworksClient) UsePolicyClient() *policy.Client {
	if me.policyConn != nil {
		return me.policyConn
	}

	me.policyConn, _ = policy.NewClient(me.Credential, me.HttpProfile)

	return me.policyConn
}

func (me *CdnetworksClient) UsePolicyAttachmentClient() *userManage.Client {
	if me.userManageConn != nil {
		return me.userManageConn
	}

	me.userManageConn, _ = userManage.NewClient(me.Credential, me.HttpProfile)

	return me.userManageConn
}

func (me *CdnetworksClient) UseUserManageClient() *userManage.Client {
	if me.userManageConn != nil {
		return me.userManageConn
	}

	me.userManageConn, _ = userManage.NewClient(me.Credential, me.HttpProfile)

	return me.userManageConn
}
