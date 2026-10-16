# ListDashboardsFolder

This API is used to query the dashboard group list.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v2/{{project_id}}/aom/dashboards-folder`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
    - To query the instances in an enterprise project, enter the enterprise project ID.
    - To query the instances in all enterprise projects, enter **all_granted_eps**.
```

## Examples

```bash
hcloud AOM ListDashboardsFolder/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].created
    integer    Time when the dashboard group was created.
  [N].updated
    integer    Time when the dashboard group was modified.
  [N].created_by
    string    Account that created the dashboard group.
  [N].dashboard_ids.[N]
    array<string>    List of dashboard IDs in the dashboard group.
  [N].display
    boolean    Whether to display the dashboard group.
  [N].enterprise_project_id
    string    Enterprise project ID. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
  [N].folder_id
    string    Dashboard group ID.
  [N].folder_title
    string    Dashboard group name.
  [N].folder_title_en
    string    Dashboard group name.
  [N].is_template
    boolean    Whether the dashboard group is the default one.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "created": 1712474334896,
    "dashboard_ids": [
      "07994ceb-****-****-****-1e****3d****"
    ],
    "display": true,
    "enterprise_project_id": "0",
    "folder_id": "16ea61ea-**-****-****-cd****a3190a",
    "folder_title": "Dashboard",
    "folder_title_en": "Historical Dashboards",
    "is_template": false,
    "updated": 0
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
