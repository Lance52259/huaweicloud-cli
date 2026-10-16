# ShowDashBoard

This API is used to query dashboard details.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v2/{{project_id}}/aom/dashboards/{{dashboard_id}}`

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
  --dashboard_id
    required    string    path    Dashboard ID.
  --version
    required    string    query    Dashboard version.
```

## Examples

```bash
hcloud AOM ShowDashBoard/v2 --cli-profile=profileName --project_id=value --dashboard_id=value --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  project_id
    string    Project ID, which can be obtained from the console or by calling an API. For details, see [Obtaining a Project ID](aom_04_0024.xml).
  dashboard_type
    string    Dashboard type.
  dashboard_title
    string    Dashboard name.
  dashboard_title_en
    string    Dashboard name.
  dashboard_id
    string    Dashboard ID.
  version
    string    Dashboard version.
  enterprise_project_id
    string    ID of the enterprise project to which the dashboard belongs. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
  folder_name
    string    Dashboard group name.
  folder_id
    string    Dashboard group ID.
  sync_data
    string    Number of dashboards to be synchronized.
  is_create_action
    boolean    Whether to add a dashboard.
    - false: Update a dashboard.
    - true: Add a dashboard.
  dashboard_tags.[N].{*}
    string    Dashboard tag.
  is_favorite
    boolean    Whether to add the dashboard to favorites.
    - true: Add a dashboard to favorites.
    - false: Do not add a dashboard to favorites.
  created
    integer    Time when the dashboard was created.
  updated
    integer    Time when the dashboard was updated.
  created_by
    string    Name of the account for adding the dashboard.
  updated_by
    string    Name of the account for updating the dashboard.
  charts
    object    Dashboard graph details.
  templating
    object    List of dashboard variables.
  display
    boolean    Display or not.
  query_count
    integer    Total number of queries.
  time_range
    string    Default time range for query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created": 1719327521188,
  "created_by": "aom_ops_user2",
  "dashboard_id": "f80****4-0**3-4**f-b**9-b****f32f**f",
  "dashboard_tags": [
    {}
  ],
  "dashboard_title": "aom_dashboard",
  "dashboard_type": "dashboard",
  "display": true,
  "enterprise_project_id": "0",
  "folder_name": "Dashboard Group",
  "is_create_action": false,
  "is_favorite": false,
  "project_id": "2a****56cc****7f83****891b****cf",
  "query_count": 0,
  "sync_data": "{\"dashboard_id\":\"f80****4-0**3-4**f-b**9-b****f32f**f\",\"version\":\"v1\",\"folder_id\":null,\"is_create_action\":true}",
  "templating": {},
  "updated": 1719327521188,
  "version": "v1"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
