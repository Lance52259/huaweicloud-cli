# HCloud CLI

HUAWEI CLOUD CLI (HCloud CLI) is a management tool built based on HUAWEI CLOUD OpenAPI. The owner of the software is the current user. You can use this tool to call HUAWEI CLOUD OpenAPI to manage your HUAWEI CLOUD resources. The commands provided by this tool correspond to HUAWEI CLOUD OpenAPI.

## Features

HCloud CLI is developed based on the Go language. It parses and executes commands using OpenAPI as the metadata driver, and interacts with HUAWEI CLOUD OpenAPI using HTTPS. HCloud CLI has the following features:
 * A single executable file is provided, which is green and free of installation. You can use HCloud CLI after decompressing the executable file.
 * Multiple OSs, including Linux, Windows, and macOS, are supported.
 * It is easy to expand. You can use this tool to encapsulate HUAWEI CLOUD OpenAPI and expand functions as required.

## Use

Example for using HCloud CLI
 * Lists system-level help information.
    hcloud --help   
 * Lists help information about the configuration function.
    hcloud configure --help   
 * Initializes configurations.
    hcloud configure init   
 * Lists available APIs of a service.
    hcloud Anti-DDoS --help  
 * Lists parameters of an API.
    hcloud Anti-DDoS ListDDosStatus --help    
 * Calls an API after initializing configurations.
    hcloud Anti-DDoS ListDDosStatus --profile=default 
 * Calls an API when the configurations are not initialized.
    hcloud Anti-DDoS ListDDosStatus --region=region --access-key=accessKey --secret-key=secretKey  
    
For more information, see HCloud CLI [User Guide](https://support.huaweicloud.com/intl/en-us/productdesc-hcli/hcli_01.html).

## Set parameters

According to the HUAWEI CLOUD OpenAPI usage specifications, the following personal data must be configured to ensure the normal use of HCloud CLI:
 * profile: name of a profile. HCloud CLI supports multiple configuration records, which are distinguished by the profile name.
 * mode: HUAWEI CLOUD supports token- and AK/SK-based authentication. AK/SK-based authentication is recommended.
 * [project-id](https://support.huaweicloud.com/intl/en-us/api-projectman/projectman_api_1005.html): project ID.
 * [region](https://support.huaweicloud.com/intl/en-us/iam_faq/iam_01_0011.html): region.
 * [security-token](https://support.huaweicloud.com/intl/en-us/api-iam/iam_04_0002.html): temporary token obtained by a user, which must be used together with the temporary AK/SK.
 * [X-Auth-Token](https://support.huaweicloud.com/intl/en-us/api-iam/iam_30_0000.html): access token issued by the system to an IAM user. It carries information such as the user identity and permissions.
 * [domain-id](https://support.huaweicloud.com/intl/en-us/api-iam/iam_17_0002.html): ID of the account to which the IAM user belongs.
 * [access-key](https://support.huaweicloud.com/intl/en-us/usermanual-ca/zh-cn_topic_0046606340.html):
An access key ID (AK) is your long-term identity credential on HUAWEI CLOUD. You can use an AK to sign requests for calling HUAWEI CLOUD APIs. An AK is used together with an SK to sign requests cryptographically, ensuring that the requests are secret, complete, and correct.
 * [secret-key](https://support.huaweicloud.com/intl/en-us/usermanual-ca/zh-cn_topic_0046606340.html):
A secret access key (SK) is your long-term identity credential on HUAWEI CLOUD. An AK is used together with an SK to sign requests cryptographically, ensuring that the requests are secret, complete, and correct.

The preceding information is required for API authentication and is transparently transmitted to HUAWEI CLOUD API Gateway when HCloud CLI calls Open APIs. You can run the configure command to encrypt the preceding information and save the encrypted information to the config.json file in the home directory of the current user. By default, the information is permanently stored unless you run the configure command to delete the information or directly delete the config.json file. You can also directly enter related configurations in the command to call an API without saving them locally.

The configuration information is stored in the following path:
 * Linux OS: /home/{Current username}/.hcloud/config.json
 * Windows OS: C:\Users\{Current username}\.hcloud\config.json
 * macOS: /Users/{Current username}/.hcloud/config.json

## Logs

Error information generated when HCloud CLI is used is logged. The default log level is error, the maximum log file size is 20 MB, and the log retention period is 90 days.

You can modify log configurations by setting the following parameters:
 * level: log level. The value can be info, warning, or error.
 * max-file-num: maximum number of log files that can be retained.
 * max-file-size: maximum size of a log file, in MB.
 * retention-period: retention period of log files, in days.

Logs are stored in the following directory:
 * Linux OS: /home/{Current username}/.hcloud/log
 * Windows OS: C:\Users\{Current username}\.hcloud\log
 * macOS: /Users/{Current username}/.hcloud/log

## User Guide

 * [User Guide](https://support.huaweicloud.com/intl/en-us/productdesc-hcli/hcli_01.html)
