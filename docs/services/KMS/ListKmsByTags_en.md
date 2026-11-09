# ListKmsByTags

- Description: This API is used to query a key instance. You can use tags to filter and check CMK details.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/{{resource_instances}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_instances
    required    string    path    Resource instance. Its value is **resource_instances**.
  --action
    optional    string    body    Operation type. It can be:
     - filter: Filter record.
     - count: Count the total number of records.
  --limit
    optional    string    body    Number of records to be queried. This parameter does not need to be specified if **action** is set to **count**. If **action** is set to **filter**, the parameter defaults to **10**.
    The value of **limit** is in the range 1 to 1,000.
  --matches.[N].key
    optional    string    body    Key.
    A tag key can contain a maximum of 36 Unicode characters. This parameter cannot be left blank. It cannot contain ASCII characters (0–31), asterisks (*), angle brackets (< and >), backslashes (\), and equal signs (=).
  --matches.[N].value
    optional    string    body    Value
    A tag value contains a maximum of 43 Unicode characters and can be left blank. It cannot contain ASCII characters (0–31), asterisks (*), angle brackets (< and >), backslashes (\), and equal signs (=).
  --offset
    optional    string    body    Index location. The query starts from the next piece of data indexed by this parameter. When data on a page is queried, the value in the response body of the previous page is transferred to this parameter. (If **action** is set to **count**, you do not need to set this parameter.) If the **action** is set to **filter**, **offset** defaults to **0**.
    The value of **offset** must be a number and cannot be negative.
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff
  --tags.[N].key
    optional    string    body    Key.
    A tag key can contain a maximum of 36 Unicode characters. This parameter cannot be left blank. It cannot contain ASCII characters (0–31), asterisks (*), angle brackets (< and >), backslashes (\), and equal signs (=).
  --tags.[N].values.[N]
    optional    array<string>    body    Tag value set.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS ListKmsByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS ListKmsByTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "limit": "string",
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "offset": "string",
    "sequence": "string",
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_instances": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS ListKmsByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].resource_detail.key_id
    string    Key ID.
  resources.[N].resource_detail.domain_id
    string    User domain ID.
  resources.[N].resource_detail.key_alias
    string    Key alias.
  resources.[N].resource_detail.realm
    string    Key realm.
  resources.[N].resource_detail.key_spec
    string    Key generation algorithm. Its value can be:
     - AES_256
     - RSA_2048
     - RSA_3072
     - RSA_4096
     - EC_P256
     - EC_P384
  resources.[N].resource_detail.key_usage
    string    Key usage.
    - ENCRYPT_DECRYPT
    - SIGN_VERIFY
  resources.[N].resource_detail.key_description
    string    Key description.
  resources.[N].resource_detail.creation_date
    string    Time when the key was created. The timestamp indicates the total seconds past the start of the epoch date (January 1, 1970).
  resources.[N].resource_detail.scheduled_deletion_date
    string    Time when the key was scheduled to be deleted. The timestamp indicates the total seconds past the start of the epoch date (January 1, 1970).
  resources.[N].resource_detail.key_state
    string    Key status, which matches the regular expression **^[1-5]{1}$**. It can be:
     - 1: to be activated
     - 2: enabled
     - 3: disabled
     - 4: pending deletion
     - 5: pending import
  resources.[N].resource_detail.default_key_flag
    string    Master key identifier. The value is **1** for default master keys and **0** for non-default master keys.
  resources.[N].resource_detail.key_type
    string    Key type.
  resources.[N].resource_detail.expiration_time
    string    Time when the key material expires. The timestamp indicates the total seconds past the start of the epoch date (January 1, 1970).
  resources.[N].resource_detail.origin
    string    Key source. It can be:
     - kms: The key material was generated by KMS.
     - external: The key material was imported.
  resources.[N].resource_detail.key_rotation_enabled
    string    Key rotation status. The default value is **false**, indicating that key rotation is disabled.
  resources.[N].resource_detail.sys_enterprise_project_id
    string    Enterprise project ID. Its default value is **0**.
     - For users who have enabled the enterprise project function, this value indicates that resources are in the default enterprise project.
     - For users who have not enabled the enterprise project function, this value indicates that resources are not in the default enterprise project.
  resources.[N].resource_detail.keystore_id
    string    keystore id
  resources.[N].resource_name
    string    Resource name. This parameter is an empty string by default.
  resources.[N].tags.[N].key
    string    Key.
    A tag key can contain a maximum of 36 Unicode characters. This parameter cannot be left blank. It cannot contain ASCII characters (0–31), asterisks (*), angle brackets (< and >), backslashes (\), and equal signs (=).
  resources.[N].tags.[N].value
    string    Value
    A tag value contains a maximum of 43 Unicode characters and can be left blank. It cannot contain ASCII characters (0–31), asterisks (*), angle brackets (< and >), backslashes (\), and equal signs (=).
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": [
        {
          "creation_date": 1521449277000,
          "default_key_flag": 0,
          "domain_id": "4B688Fb77412Aee5570E7ecdbeB5afdc",
          "expiration_time": "",
          "key_alias": "tagTest_xmdmi",
          "key_description": "123",
          "key_id": "90c03e67-5534-4ed0-acfa-89780e47a535",
          "key_rotation_enabled": false,
          "key_state": 2,
          "key_type": 1,
          "origin": "kms",
          "realm": "test",
          "scheduled_deletion_date": "",
          "sys_enterprise_project_id": "0"
        }
      ],
      "resource_id": "90c03e67-5534-4ed0-acfa-89780e47a535",
      "resource_name": "tagTest_xmdmi",
      "tags": [
        {
          "key": "key",
          "value": "testValue!"
        },
        {
          "key": "haha",
          "value": "testValue"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
