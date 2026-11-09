# ListKeys

- Description: This API is used to query all the keys of a user.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/list-keys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. If the enterprise project function is not enabled, you do not need to set this parameter.
    If the enterprise project function is enabled, you can set this parameter when querying a resource. If this parameter is not specified, the system searches for the required resource in all the enterprise projects that you have permissions for.
    In this case, the value of **enterprise_project_id** is **all**. The parameter value must meet one of the following requirements:
    - Is **all**
    - Is **0**
    - Matches the regular expression ^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$.
  --key_spec
    optional    string    body    Key generation algorithm. The default value is **AES_256**. To query all keys (including asymmetric keys), set the parameter to **ALL**.
     - AES_256
     - RSA_2048
     - RSA_3072
     - RSA_4096
     - EC_P256
     - EC_P384
     - ALL
  --key_state
    optional    string    body    Key status, which matches the regular expression **^[1-5]{1}$**. It can be:
      - 1: to be activated
      - 2: enabled
      - 3: disabled
      - 4: pending deletion
      - 5: pending import
  --limit
    optional    string    body    Number of returned records. If the number of retrieved results is greater than this value, **true** is returned for the response parameter **truncated**, indicating that multiple pages of results are retrieved. The value cannot exceed the maximum number of keys. Example: **100**
  --marker
    optional    string    body    Start position of pagination query. If **truncated** is **true** in the response, you can send consecutive requests to obtain more records. Set **marker** to the value of **next_marker** in the response. Example: 10
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS ListKeys --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS ListKeys --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enterprise_project_id": "string",
    "key_spec": "AES_256",
    "key_state": "string",
    "limit": "string",
    "marker": "string",
    "sequence": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS ListKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  keys.[N]
    array<string>    Key ID
  key_details.[N].key_id
    string    Key ID.
  key_details.[N].domain_id
    string    User domain ID.
  key_details.[N].key_alias
    string    Key alias.
  key_details.[N].realm
    string    Key realm.
  key_details.[N].key_spec
    string    Key generation algorithm. Its value can be:
     - AES_256
     - RSA_2048
     - RSA_3072
     - RSA_4096
     - EC_P256
     - EC_P384
  key_details.[N].key_usage
    string    Key usage.
    - ENCRYPT_DECRYPT
    - SIGN_VERIFY
  key_details.[N].key_description
    string    Key description.
  key_details.[N].creation_date
    string    Time when the key was created. The timestamp indicates the total seconds past the start of the epoch date (January 1, 1970).
  key_details.[N].scheduled_deletion_date
    string    Time when the key was scheduled to be deleted. The timestamp indicates the total seconds past the start of the epoch date (January 1, 1970).
  key_details.[N].key_state
    string    Key status, which matches the regular expression **^[1-5]{1}$**. It can be:
     - 1: to be activated
     - 2: enabled
     - 3: disabled
     - 4: pending deletion
     - 5: pending import
  key_details.[N].default_key_flag
    string    Master key identifier. The value is **1** for default master keys and **0** for non-default master keys.
  key_details.[N].key_type
    string    Key type.
  key_details.[N].expiration_time
    string    Time when the key material expires. The timestamp indicates the total seconds past the start of the epoch date (January 1, 1970).
  key_details.[N].origin
    string    Key source. It can be:
     - kms: The key material was generated by KMS.
     - external: The key material was imported.
  key_details.[N].key_rotation_enabled
    string    Key rotation status. The default value is **false**, indicating that key rotation is disabled.
  key_details.[N].sys_enterprise_project_id
    string    Enterprise project ID. Its default value is **0**.
     - For users who have enabled the enterprise project function, this value indicates that resources are in the default enterprise project.
     - For users who have not enabled the enterprise project function, this value indicates that resources are not in the default enterprise project.
  key_details.[N].keystore_id
    string    keystore id
  next_marker
    string    Value of **marker** used for obtaining the next page of results. If **truncated** is **false**, **next_marker** is left blank.
  truncated
    string    Whether there is a next page of results:
     - true: There is a next page.
     - false: This is the last page.
  total
    integer    Total number of keys.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "key_details": [
    {
      "creation_date": "1502799822000",
      "default_key_flag": "0",
      "domain_id": "00074811d5c27c4f8d48bb91e4a1dcfd",
      "expiration_time": "1501578672000",
      "key_alias": "test",
      "key_description": "key_description",
      "key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
      "key_rotation_enabled": "true",
      "key_spec": "AES_256",
      "key_state": "2",
      "key_type": "1",
      "key_usage": "ENCRYPT_DECRYPT",
      "origin": "kms",
      "realm": "cn-north-7",
      "scheduled_deletion_date": "",
      "sys_enterprise_project_id": "0"
    },
    {
      "creation_date": "1502799822000",
      "default_key_flag": "0",
      "domain_id": "00074811d5c27c4f8d48bb91e4a1dcfd",
      "expiration_time": "1501578672000",
      "key_alias": "test",
      "key_description": "key_description",
      "key_id": "2e258389-bb1e-4568-a1d5-e1f50adf70ea",
      "key_rotation_enabled": "true",
      "key_spec": "AES_256",
      "key_state": "2",
      "key_type": "1",
      "key_usage": "ENCRYPT_DECRYPT",
      "origin": "kms",
      "realm": "realm",
      "scheduled_deletion_date": "",
      "sys_enterprise_project_id": "0"
    }
  ],
  "keys": [
    "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
    "2e258389-bb1e-4568-a1d5-e1f50adf70ea"
  ],
  "next_marker": "",
  "total": 2,
  "truncated": "false"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
