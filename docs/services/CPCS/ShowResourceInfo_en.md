# ShowResourceInfo

This API is used to query the resource distribution information of a tenant.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/resource-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CPCS ShowResourceInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cloud_service.service_num
    integer    Number of cloud native cryptographic service services enabled by the current tenant (only services in the whitelist are considered).
  cloud_service.resource_num
    integer    Total number of cloud native cryptographic service resource instances of the current tenant.
  cloud_service.resource_distribution.kms
    integer    Number of KMS keys.
  ccsp_service.cluster_num
    integer    Number of cryptographic service clusters owned by the current tenant.
  ccsp_service.instance_num
    integer    Number of cryptographic service instances owned by the current tenant.
  ccsp_service.instance_quota
    integer    Number of cryptographic service instance quotas that can be created by the current tenant.
  ccsp_service.instance_distribution.encrypt_decrypt
    integer    Number of encryption and decryption service instances.
  ccsp_service.instance_distribution.sign_verify
    integer    Number of signature and verification service instances.
  ccsp_service.instance_distribution.kms
    integer    Number of KMS instances.
  ccsp_service.instance_distribution.timestamp
    integer    Number of timestamp service instances.
  ccsp_service.instance_distribution.colla_sign
    integer    Number of collaborative signature service instances.
  ccsp_service.instance_distribution.otp
    integer    Number of OTP service instances.
  ccsp_service.instance_distribution.db_encrypt
    integer    Number of database encryption service instances.
  ccsp_service.instance_distribution.file_encrypt
    integer    Number of file encryption service instances.
  ccsp_service.instance_distribution.digit_seal
    integer    Number of digital signature service instances.
  ccsp_service.instance_distribution.ssl_vpn
    integer    Number of SSL VPN service instances.
  vsm.cluster_num
    integer    Number of VSM clusters owned by the current tenant.
  vsm.cpcs_cluster_num
    integer    Number of VSM clusters created and managed by CPCS for the current tenant.
  vsm.instance_num
    integer    Number of VSM instances owned by the current tenant.
  vsm.cpcs_instance_num
    integer    Number of VSM instances created and managed by CPCS for the current tenant.
  vsm.instance_quota
    integer    Number of VSM instances allocated to the current tenant.
  app.app_num
    integer    Number of simple applications created by the current tenant in CPCS.
  kms.total_num
    integer    Number of KMS keys.
  kms.result.aes_256
    integer    Number of AES_256 algorithm keys.
  kms.result.sm4
    integer    Number of SM4 algorithm keys.
  kms.result.rsa_2048
    integer    Number of RSA_2048 algorithm keys.
  kms.result.rsa_3072
    integer    Number of RSA_3072 algorithm keys.
  kms.result.rsa_4096
    integer    Number of RSA_4096 algorithm keys.
  kms.result.ec_p256
    integer    Number of EC_P256 algorithm keys.
  kms.result.ec_p384
    integer    Number of EC_P384 algorithm keys.
  kms.result.sm2
    integer    Number of SM2 algorithm keys.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app": {
    "app_num": 20
  },
  "ccsp_service": {
    "cluster_num": 10,
    "instance_distribution": {
      "colla_sign": 4,
      "db_encrypt": 4,
      "digit_seal": 4,
      "encrypt_decrypt": 10,
      "file_encrypt": 6,
      "kms": 4,
      "otp": 4,
      "sign_verify": 4,
      "ssl_vpn": 2,
      "timestamp": 4
    },
    "instance_num": 46,
    "instance_quota": 80
  },
  "cloud_service": {
    "resource_distribution": {
      "kms": 10
    },
    "resource_num": 10,
    "service_num": 1
  },
  "kms": {
    "result": {
      "aes_256": 10,
      "ec_p256": 4,
      "ec_p384": 4,
      "rsa_2048": 4,
      "rsa_3072": 4,
      "rsa_4096": 4,
      "sm2": 6,
      "sm4": 4
    },
    "total_num": 40
  },
  "vsm": {
    "cluster_num": 10,
    "cpcs_cluster_num": 7,
    "cpcs_instance_num": 21,
    "instance_num": 30,
    "instance_quota": 40
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
