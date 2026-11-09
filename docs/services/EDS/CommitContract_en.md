# CommitContract

Submit the contract

- Service: EDS (EDS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/contracts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connector_id
    required    string    path    Connector id, specifies the id of the connector under the data exchange space
  --instance_id
    required    string    path    Instance id, which is the instance id of the enabled data exchange space.
  --approver_id
    optional    string    body    Approver id
  --approver_name
    optional    string    body    Approver name
  --contract_description
    optional    string    body    Contract description.
  --contract_name
    optional    string    body    Contract name
  --offer_id
    optional    string    body    offer ID
  --offer_name
    optional    string    body    offer name
  --owner_connector_id
    optional    string    body    Provider connector id.
  --owner_connector_name
    optional    string    body    Provider connector name
  --subscribe_connector_id
    optional    string    body    Subscription connector id
  --subscribe_connector_name
    optional    string    body    Subscription connector name
  --subscriber_id
    optional    string    body    Subscriber id.
  --subscriber_name
    optional    string    body    Subscriber name.
  --use_control_policies.[N].action
    optional    string    body    Restricted operation
  --use_control_policies.[N].additional_attributes.{*}
    optional    string    body    Extended attribute of a policy.
  --use_control_policies.[N].application.[N]
    optional    array<string>    body    Restricted applications list
  --use_control_policies.[N].how_many
    optional    integer    body    Limit the number of usage times.
  --use_control_policies.[N].when
    optional    object    body    Restricted use time
  --use_control_policies.[N].where.[N]
    optional    array<string>    body    List of restricted locations
  --use_control_policies.[N].who.[N]
    optional    array<string>    body    Restricted user list
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EDS CommitContract --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EDS CommitContract --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
          "{*}": "value"
        },
        "application": [
          {}
        ],
        "how_many": 0,
        "when": {},
        "where": [
          {}
        ],
        "who": [
          {}
        ]
      }
    ]
  },
  "path": {
    "connector_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EDS CommitContract --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  contract_id
    string    Contract id
  contract_name
    string    Contract name
  result_code
    string    Contract operation result code
  result_description
    string    Contract operation result description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "contract_id": "string",
  "contract_name": "string",
  "result_code": "string",
  "result_description": "string"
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
