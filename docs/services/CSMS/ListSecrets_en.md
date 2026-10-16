# ListSecrets

This API is used to query all secrets created by the current user in the current project.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/secrets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --event_name
    optional    string    query    When an event name is specified, only the secrets associated with the event are returned.
  --limit
    optional    string    query    Specifies the number of records on each page.
    Default value: 50
  --marker
    optional    string    query    Start secret name of pagination query. If this parameter is left blank, only the first page is queried.
```

## Examples

```bash
hcloud CSMS ListSecrets --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  secrets.[N].id
    string    Resource identifier of a secret
  secrets.[N].name
    string    Secret name
  secrets.[N].state
    string    Secret status. Its value can be:
              **ENABLED**
              **DISABLED**
              **PENDING_DELETE**
              **FROZEN**
  secrets.[N].kms_key_id
    string    ID of the KMS CMK used to encrypt a secret value.
  secrets.[N].description
    string    Description of a secret
  secrets.[N].create_time
    integer    Secret creation time. The value is a timestamp, that is, the total number of seconds on January 1, 1970 to the current time.
  secrets.[N].update_time
    integer    Time when a secret was last updated. The value is a timestamp, that is, the total number of seconds on January 1, 1970 to the current time.
  secrets.[N].scheduled_delete_time
    integer    Time when a secret is scheduled to be deleted. The value is a timestamp, that is, the total number of seconds on January 1, 1970 to the current time.
    If the secret is not in the deletion plan, the value of this parameter is null.
  secrets.[N].secret_type
    string    Secret type.
    - COMMON: Common secret (default) stores sensitive information in the application system.
    - RDS: RDS secrets. RDS secrets are used to store RDS account information.(This value is no longer supported and is replaced by RDS-FG.)
    - RDS-FG：RDS secrets. RDS secrets are used to store RDS account information.
    - GaussDB-FG：GaussDB secrets. GaussDB secrets are used to store GaussDB account information.
  secrets.[N].auto_rotation
    boolean    Automatic rotation
    The value can be true (enabled) or false (disabled). The default value is false.
  secrets.[N].rotation_period
    string    Rotation period
    Constraints: 6 hours - 8,760 hours (365 days)
    Type: Integer[unit]. Integer indicates the time length. unit indicates the time unit, which can be d (day), h (hour), m (minute), or s (second). For example, 1d indicates one day, and 24h also indicates one day.
    Note: This parameter is mandatory when automatic rotation is enabled.
  secrets.[N].rotation_config
    string    Rotation configuration
    Constraints: The value contains a maximum of 1,024 characters.
    This parameter is mandatory when secret_type is RDS-FG or GaussDB-FG. The parameter format is {"InstanceId":"","SecretSubType":""}.
    Description: InstanceId indicates the instance ID, and SecretSubType indicates the rotation subtype. The value can be SingleUser or MultiUser.
    SingleUser: Single-user rotation is used. A new password is created for the account for each rotation.
    MultiUser: Dual-user rotation is used. The users are labeled as SYSCURRENT and SYSPREVIOUS, respectively. During secret rotation, the password of the account who is labeled as SYSPREVIOUS is reset, and a random password is generated. Then, the labels are switched for the users.
  secrets.[N].rotation_time
    integer    Rotation timestamp
  secrets.[N].next_rotation_time
    integer    Next rotation timestamp
  secrets.[N].event_subscriptions.[N]
    array<string>    Basic event type
  secrets.[N].enterprise_project_id
    string    Enterprise project ID
  secrets.[N].rotation_func_urn
    string    Specifies the URN of a FunctionGraph function.
  page_info.next_marker
    string    Query address of the next page (name of the secret at the end of the current page, name of the secret at the start of the next page).
  page_info.previous_marker
    string    Name of the start secret on the current page and name of the end secret on the previous page.
  page_info.current_count
    integer    Number of records returned on this page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "secret-name-test",
    "previous_marker": "secret-name-test"
  },
  "secrets": [
    {
      "auto_rotation": true,
      "create_time": 1581507580000,
      "description": "description",
      "event_subscriptions": [
        "pocEvent"
      ],
      "id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
      "kms_key_id": "b168fe00ff56492495a7d22974df2d0b",
      "name": "secret-name-test",
      "next_rotation_time": 1668629140000,
      "rotation_config": "{'InstanceId':'indstance id','SecretSubType':'MultiUser'}",
      "rotation_period": "1d",
      "rotation_time": 1668567940000,
      "scheduled_delete_time": 1581507580000,
      "secret_type": "RDS-FG",
      "state": "ENABLED",
      "update_time": 1581507580000
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
