# ShowContract

Querying a Contract

- Service: EDS (EDS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/contracts/{{contract_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connector_id
    required    string    path    Connector id, specifies the id of the connector under the data exchange space
  --contract_id
    required    string    path    Contract id
  --instance_id
    required    string    path    Instance id, which is the instance id of the enabled data exchange space.
```

## Examples

```bash
hcloud EDS ShowContract --cli-profile=profileName --project_id=value --connector_id=value --contract_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  contract_name
    string    Contract name
  contract_description
    string    Contract description.
  owner_connector_id
    string    Provider connector id.
  owner_connector_name
    string    Provider connector name
  subscribe_connector_id
    string    Subscription connector id
  subscribe_connector_name
    string    Subscription connector name
  subscriber_name
    string    Subscriber name.
  subscriber_id
    string    Subscriber id.
  approver_id
    string    Approver id
  approver_name
    string    Approver name
  offer_id
    string    offer ID
  offer_name
    string    offer name
  use_control_policies.[N].action
    string    Restricted operation
  use_control_policies.[N].when
    object    Restricted use time
  use_control_policies.[N].how_many
    integer    Limit the number of usage times.
  use_control_policies.[N].where.[N]
    array<string>    List of restricted locations
  use_control_policies.[N].who.[N]
    array<string>    Restricted user list
  use_control_policies.[N].application.[N]
    array<string>    Restricted applications list
  use_control_policies.[N].additional_attributes.{*}
    string    Extended attribute of a policy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "approver_id": "string",
  "approver_name": "string",
  "contract_description": "string",
  "contract_name": "string",
  "offer_id": "string",
  "offer_name": "string",
  "owner_connector_id": "string",
  "owner_connector_name": "string",
  "subscribe_connector_id": "string",
  "subscribe_connector_name": "string",
  "subscriber_id": "string",
  "subscriber_name": "string",
  "use_control_policies": [
    {
      "action": "VIEW",
      "additional_attributes": {
        "{*}": "string"
      },
      "application": [
        "string"
      ],
      "how_many": 0,
      "when": {},
      "where": [
        "string"
      ],
      "who": [
        "string"
      ]
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
