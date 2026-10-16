# ListProjects

This API is used to query the enterprise project information of a tenant.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/region-projects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CBR ListProjects --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  projects.[N].domain_id
    string    Domain ID
  projects.[N].is_domain
    boolean    The value is **false**.
  projects.[N].parent_id
    string    ID of the specific project or account ID of a specific system project
  projects.[N].name
    string    Name
  projects.[N].description
    string    Description
  projects.[N].id
    string    Project ID
  projects.[N].enabled
    boolean    Enabling status of the project
  projects.[N].links.self
    string    Link information
  links.self
    string    Link information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "self": "https://iam.cloud.com:31943/v3/auth/projects"
  },
  "projects": [
    {
      "description": "",
      "domain_id": "5ba348512fd541c3a57c9bb2196108f8",
      "enabled": true,
      "id": "45a3afcc926f47d08b9375694b062193",
      "is_domain": false,
      "links": {
        "self": "https://iam.cloud.com:31943/v3/projects/45a3afcc926f47d08b9375694b062193"
      },
      "name": "cn-hk1_yyx2",
      "parent_id": ""
    },
    {
      "description": "",
      "domain_id": "5ba348512fd541c3a57c9bb2196108f8",
      "enabled": true,
      "id": "438fe051ccb04aeabc0c8112a276a0dc",
      "is_domain": false,
      "links": {
        "self": "https://iam.cloud.com:31943/v3/projects/438fe051ccb04aeabc0c8112a276a0dc"
      },
      "name": "cn-xianhz-1",
      "parent_id": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
