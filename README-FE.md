# FE CLI

FE CLI is a command line tool built based on FE Cloud API. The owner of the software is the current user. You can use this tool to call API to manage your resources. The commands provided by this tool correspond to API.

## Features

FE CLI is developed based on the Go language. It parses and executes commands using API as the metadata driver, and interacts with API using HTTPS. FE CLI has the following features:
 * A single executable file is provided, which is green and free of installation. You can use FE CLI after decompressing the executable file.
 * Multiple OSs, including Linux, Windows, and macOS, are supported.
 * It is easy to expand. You can use this tool to encapsulate API and expand functions as required.

## Use

Example for using FE CLI
 * Lists system-level help information.                            
    fe --help   
 * Lists help information about the configuration function.                            
    fe configure --help   
 * Initializes configurations.                            
    fe configure init   
 * Lists available APIs of a service.                            
    fe ECS --help  
 * Lists parameters of an API.                            
    fe ECS NovaListServers --help  
 * Calls an API after initializing configurations.                            
    fe ECS NovaListServers --cli-profile=default 
 * Calls an API when the configurations are not initialized.                            
    fe ECS NovaListServers --cli-region=region --cli-access-key=accessKey --cli-secret-key=secretKey  
For more information, see FE CLI [User Guide](https://docs.prod-cloud-ocb.orange-business.com/en-us/usermanual/fecli/hcli_01.html).

## Set parameters

According to the API usage specifications, the following personal data must be configured to ensure the normal use of FE CLI:
 * cli-profile: name of a profile. FE CLI supports multiple profiles, which are distinguished by the profile name.
 * cli-mode: FE Cloud supports AKSK|token|agency|ecsAgency authentication. AKSK authentication is recommended.
 * [cli-project-id](https://docs.prod-cloud-ocb.orange-business.com/en-us/usermanual/fecli/hcli_09_002.html): project ID.
 * [cli-region](https://docs.prod-cloud-ocb.orange-business.com/en-us/usermanual/fecli/hcli_09_003.html): region.
 * [cli-x-auth-token](https://docs.prod-cloud-ocb.orange-business.com/en-us/usermanual/fecli/hcli_09_004.html): access token issued by the system to an IAM user. It carries information such as the user identity and permissions.
 * [cli-domain-id](https://docs.prod-cloud-ocb.orange-business.com/en-us/usermanual/fecli/hcli_09_002.html): ID of the account to which the IAM user belongs.
 * [cli-access-key](https://docs.prod-cloud-ocb.orange-business.com/en-us/usermanual/fecli/hcli_09_001.html):
An access key ID (AK) is your long-term identity credential on FE CLOUD. You can use an AK to sign requests for calling APIs. An AK is used together with an SK to sign requests cryptographically, ensuring that the requests are secret, complete, and correct.
 * [cli-secret-key](https://docs.prod-cloud-ocb.orange-business.com/en-us/usermanual/fecli/hcli_09_001.html):
A secret access key (SK) is your long-term identity credential on FE CLOUD. An AK is used together with an SK to sign requests cryptographically, ensuring that the requests are secret, complete, and correct.
 * [cli-security-token](https://docs.prod-cloud-ocb.orange-business.com/en-us/usermanual/fecli/hcli_09_005.html): temporary token obtained by a user, which must be used together with the temporary AK/SK.
 
The preceding information is required for API authentication and is transparently transmitted to API Gateway when FE CLI calls APIs. You can run the configure command to encrypt the preceding information and save the encrypted information to the config.json file in the home directory of the current user. By default, the information is permanently stored unless you run the configure command to delete the information or directly delete the config.json file. You can also directly enter related configurations in the command to call an API without saving them locally.

The configuration information is stored in the following path:
 * Linux OS: /home/{Current username}/.fe/config.json
 * Windows OS: C:\Users\{Current username}\.fe\config.json
 * macOS: /Users/{Current username}/.fe/config.json

## Logs

Error information generated when FE CLI is used is logged. If none of the parameters are specified, the default log level is error, a single log file is 20 MB, and 3 files are retained.

You can modify log configurations by setting the following parameters:
 * level: log level, which can be info, warning, or error.
 * max-file-size: maximum size (MB) of a single log file. Range: 1 to 100. Default value: 20.
 * max-file-num: the number of retained log files. The value 0 indicates that all log files are retained. Default value: 3.
 * retention-period: the number of days for retaining log files. The value 0 indicates that log files are retained permanently.

Logs are stored in the following directory:
 * Linux OS: /home/{Current username}/.fe/log
 * Windows OS: C:\Users\{Current username}\.fe\log
 * macOS: /Users/{Current username}/.fe/log

## User Guide

 * [User Guide](https://docs.prod-cloud-ocb.orange-business.com/en-us/usermanual/fecli/hcli_01.html)
