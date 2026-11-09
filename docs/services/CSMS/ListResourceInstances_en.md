# ListResourceInstances

This API is used to query secret instances. Filters user secret by tag and returns the secret list.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/csms/{{resource_instances}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_instances
    required    string    path    Its value is **resource_instances**.
  --action
    required    string    body    Operation type. It can be:
              - filter
              - count: Count total records.
  --limit
    optional    string    body    Specifies the number of records to be queried. This parameter does not need to be set when action is set to count. If action is set to filter, the default value is 10.
    The value of limit is in the ranges 1 to 1,000.
  --matches.[N].key
    optional    string    body    The field to be matched.
    Constraint: The value can only be resource_name。
  --matches.[N].value
    optional    string    body    Fuzzy matching value.
    
    Constraints: The maximum length is 255 characters, and a null value is returned if empty.
  --offset
    optional    string    body    The index location. The query starts from the next resource of the specified location. When querying data on the first page, set this parameter to the value in the response body of the previous page. If action is set to count, you do not need to set this parameter. If the **action** is set to **filter**, **offset** defaults to **0**.
             The value of offset must be a number and cannot be negative.
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff.
  --tags.[N].key
    optional    string    body    The tag key.
  --tags.[N].values.[N]
    optional    array<string>    body    Indicates the tag value set.
    Constraints: A maximum of 10 values can be contained. Tag values in a tag list must be unique. If the value list is left empty, any tag value can be matched. Multiple values in the tag list are in the OR relationship. If the key meets the requirements, a value in the request is matched.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSMS ListResourceInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSMS ListResourceInstances --skeleton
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
hcloud CSMS ListResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID
  resources.[N].resource_detail.id
    string    Resource identifier of a secret
  resources.[N].resource_detail.name
    string    Secret name
  resources.[N].resource_detail.state
    string    Secret status. Its value can be:
              **ENABLED**
              **DISABLED**
              **PENDING_DELETE**
              **FROZEN**
  resources.[N].resource_detail.kms_key_id
    string    ID of the KMS CMK used to encrypt a secret value.
  resources.[N].resource_detail.description
    string    Description of a secret
  resources.[N].resource_detail.create_time
    integer    Secret creation time. The value is a timestamp, that is, the total number of seconds on January 1, 1970 to the current time.
  resources.[N].resource_detail.update_time
    integer    Time when a secret was last updated. The value is a timestamp, that is, the total number of seconds on January 1, 1970 to the current time.
  resources.[N].resource_detail.scheduled_delete_time
    integer    Time when a secret is scheduled to be deleted. The value is a timestamp, that is, the total number of seconds on January 1, 1970 to the current time.
    If the secret is not in the deletion plan, the value of this parameter is null.
  resources.[N].resource_detail.secret_type
    string    Secret type.
    - COMMON: Common secret (default) stores sensitive information in the application system.
    - RDS: RDS secrets. RDS secrets are used to store RDS account information.(This value is no longer supported and is replaced by RDS-FG.)
    - RDS-FG：RDS secrets. RDS secrets are used to store RDS account information.
    - GaussDB-FG：GaussDB secrets. GaussDB secrets are used to store GaussDB account information.
  resources.[N].resource_detail.auto_rotation
    boolean    Automatic rotation
    The value can be true (enabled) or false (disabled). The default value is false.
  resources.[N].resource_detail.rotation_period
    string    Rotation period
    Constraints: 6 hours - 8,760 hours (365 days)
    Type: Integer[unit]. Integer indicates the time length. unit indicates the time unit, which can be d (day), h (hour), m (minute), or s (second). For example, 1d indicates one day, and 24h also indicates one day.
    Note: This parameter is mandatory when automatic rotation is enabled.
  resources.[N].resource_detail.rotation_config
    string    Rotation configuration
    Constraints: The value contains a maximum of 1,024 characters.
    This parameter is mandatory when secret_type is RDS-FG or GaussDB-FG. The parameter format is {"InstanceId":"","SecretSubType":""}.
    Description: InstanceId indicates the instance ID, and SecretSubType indicates the rotation subtype. The value can be SingleUser or MultiUser.
    SingleUser: Single-user rotation is used. A new password is created for the account for each rotation.
    MultiUser: Dual-user rotation is used. The users are labeled as SYSCURRENT and SYSPREVIOUS, respectively. During secret rotation, the password of the account who is labeled as SYSPREVIOUS is reset, and a random password is generated. Then, the labels are switched for the users.
  resources.[N].resource_detail.rotation_time
    integer    Rotation timestamp
  resources.[N].resource_detail.next_rotation_time
    integer    Next rotation timestamp
  resources.[N].resource_detail.event_subscriptions.[N]
    array<string>    Basic event type
  resources.[N].resource_detail.enterprise_project_id
    string    Enterprise project ID
  resources.[N].resource_detail.rotation_func_urn
    string    Specifies the URN of a FunctionGraph function.
  resources.[N].resource_name
    string    Resource name, which is a null string by default.
  resources.[N].tags.[N].key
    string    Name of a tag.
    The tag keys of a secret cannot have duplicate values. A tag key can be used for multiple secrets.
    You can add a maximum of 20 tags to a credential.
    Constraints: The value contains 1 to 128 characters and matches the regular expression "^((?!\\s)(?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)(?<!\\s)$".
  resources.[N].tags.[N].value
    string    Tag value.
    Constraints: The value contains a maximum of 255 characters and matches the regular expression "^([\\p{L}\\p{Z}\\p{N}_.:\\/=+\\-@]*)$".
  resources.[N].sys_tags.[N].key
    string    tag key.
  resources.[N].sys_tags.[N].value
    string    tag value.
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_id": "2d1152f2-290d-4756-a1d2-e12c14992416"
    },
    {
      "resource_detail": {
        "create_time": 1581507580000,
        "description": "",
        "id": "2d1152f2-290d-4756-a1d2-e12c14992416",
        "kms_key_id": "1213d410-ass1-1254-1a2d-3cca2sa2w554",
        "name": "example_name",
        "scheduled_delete_time": 1581507580000,
        "state": "ENABLED",
        "update_time": 1581507580000
      }
    },
    {
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value2"
        }
      ]
    },
    {
      "sys_tags": null
    },
    {
      "resource_name": "example_name"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
