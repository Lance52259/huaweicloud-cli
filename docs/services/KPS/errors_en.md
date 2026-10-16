# KPS (KPS) Error Codes

This file is the model error code table for all operations of the service KPS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| KPS.0001 |  | taskId is illegal. | Use a valid task ID. |
| KPS.0002 |  | parameter error. | Use correct parameters. |
| KPS.0005 |  | Failed task is not found. | Enter the correct task ID. |
| KPS.0006 |  | User not found. | Enter the correct username. |
| KPS.4016 |  | The key pair is not exist. | Enter a correct key pair name. |
| KPS.6004 |  | No Keypair find. | Enter a correct key pair name. |
| KPS.6005 |  | No private key managed. | Check whether the private key is managed in the cloud. |
| KPS.6008 |  | Encrypt private key failed. | Check whether the KMS key exists and is available. |
| KPS.6010 |  | Save privatekey failed. | Check whether the KMS key exists and is available. |
| KPS.6011 |  | The imported private key not match public key. | Check whether the imported public and private key match. |
| KPS.9001 |  | The token of the request is not or failed to be authenticated. | Use a valid token. |
| KPS.9002 |  | Public test service denied. | Use a non-OBT account. |
| KPS.6009 |  | Keypair verify failed. | Use the correct management verification code. |
| KPS.9003 |  | No operation permission. | Add the required permissions for the user. |
| KPS.9004 |  | The account is frozen. | The account is frozen. |
| KPS.9005 |  | The account is restricted. | The account is restricted. |
| KPS.9006 |  | Unknown user type. | Add the required permissions for the user. |

