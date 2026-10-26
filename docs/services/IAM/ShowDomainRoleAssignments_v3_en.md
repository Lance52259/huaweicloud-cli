# ShowDomainRoleAssignments

This API is used to query permissions assignment records of a specified account.
The API can be called using both the global endpoint and region-specific endpoints.

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-PERMISSION/role-assignments`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    query    Account ID.
  --include_group
    optional    boolean    query    Whether to include user group-based authorization records. The default value is true. This parameter is valid only when subject is set to user or subject.user_id is specified. true: Query authorization records of IAM users and user groups to which the IAM users belong. false: Only query authorization records of IAM users.
  --is_inherited
    optional    boolean    query    Whether to include all project-based authorization records. The default value is false. This parameter is valid only when scope is set to domain or scope.domain_id is specified. true: Query all project-based authorization records. false: Query global service authorization records.
  --page
    optional    integer    query    Page number for pagination query. The minimum value is 1. This parameter must be used together with per_page.
  --per_page
    optional    integer    query    Number of data records to be displayed on each page during pagination query. The value ranges from 1 to 50. This parameter must be specified together with page.
  --role_id
    optional    string    query    Policy ID.
  --scope
    optional    string    query    Authorization scope. The value can be project, domain, or enterprise_project. This parameter is mutually exclusive with scope.project_id, scope.domain_id, and scope.enterprise_projects_id.
    > - To view global service authorization records, set this parameter to domain or specify scope.domain_id.
    > - To view resource-based authorization records, set this parameter to domain and is_inherited to true.
    > - To view project-based authorization records, set this parameter to project or specify scope.project_id.
    > - To view enterprise project-based authorization records, set this parameter to enterprise_project or specify scope.enterprise_project_id.
  --scope.domain_id
    optional    string    query    Account ID.
  --scope.enterprise_projects_id
    optional    string    query    ID of the authorized enterprise project.
  --scope.project_id
    optional    string    query    Project ID.
  --subject
    optional    string    query    Principal. The value can be user, group, or agency. This parameter is exclusive with subject.user_id, subject.group_id, and subject.agency_id.
  --subject.agency_id
    optional    string    query    Agency ID.
  --subject.group_id
    optional    string    query    ID of the user group.
  --subject.user_id
    optional    string    query    ID of the IAM user.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM ShowDomainRoleAssignments/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM ShowDomainRoleAssignments/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_id": "value",
    "include_group": true,
    "is_inherited": true,
    "page": 1,
    "per_page": 1,
    "role_id": "value",
    "scope": "value",
    "scope.domain_id": "value",
    "scope.enterprise_projects_id": "value",
    "scope.project_id": "value",
    "subject": "value",
    "subject.agency_id": "value",
    "subject.group_id": "value",
    "subject.user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM ShowDomainRoleAssignments/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of returned authorization records.
  role_assignments.[N].user.id
    string    IAM user ID.
  role_assignments.[N].role.id
    string    Permission ID.
  role_assignments.[N].group.id
    string    User group ID.
  role_assignments.[N].agency.id
    string    Agency ID.
  role_assignments.[N].scope.project.id
    string    IAM project ID.
  role_assignments.[N].scope.domain.id
    string    Global service ID.
  role_assignments.[N].scope.enterprise_project.id
    string    Enterprise project ID.
  role_assignments.[N].is_inherited
    boolean    Whether the authorization is based on all projects.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "role_assignments": {
    "group": {
      "id": "07609e7eb200250a3f7dc003cb7a4e2d"
    },
    "is_inherited": true,
    "role": {
      "id": "11e5c42d20cc349a2b9e2f8afd253f50c"
    },
    "scope": {
      "domain": {
        "id": "d78cbac186b744899480f25bd022f468"
      }
    }
  },
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
