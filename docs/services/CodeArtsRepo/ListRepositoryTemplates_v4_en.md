# ListRepositoryTemplates

Template repository list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repository-templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --type
    required    string    query    **Definition**:
    Automatically create a pipeline.
    **Constraints**:
    N/A
    **Value range**:
    - SYSTEM, USER: personal and official templates
    - SYSTEM: official template
    - USER: personal template
    **Default value**:
    N/A
  --date_order
    optional    string    query    **Definition:**
    Sort template repositories by creation time.
    **Constraints:**
    N/A.
    **Value range:**
    - **up**: Ascending order.
    - **down**: Descending order.
    **Default value:**
    N/A.
  --enter_type
    optional    string    query    **Definition:**
    Competition type.
    **Constraints:**
    N/A.
    **Value range:**
    - **AI**.
    - **Big data**.
    - **Mini program**.
    - **Microservice**.
    **Default value:**
    N/A.
  --language
    optional    string    query    **Definition:**
    Programming language.
    **Constraints:**
    N/A.
    **Value range:**
    - **ArkTS**.
    - **ASP.NET**.
    - **C**.
    - **C#**.
    - **C++**.
    - **Go**.
    - **Groovy**.
    - **HTML**.
    - **Java**.
    - **NodeJS**.
    - **OTHERS**.
    - **PHP**.
    - **Python**.
    **Default value:**
    N/A.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --pipeline
    optional    string    query    **Definition:**
    Whether to support automatic pipeline creation.
    **Constraints:**
    N/A.
    **Value range:**
    - **SupportPipeline**: Yes.
    - **UnsupportedPipeline**: No.
    **Default value:**
    N/A.
  --platform
    optional    string    query    **Definition:**
    Application type.
    **Constraints:**
    N/A.
    **Value range:**
    - **Android**.
    - **Console**.
    - **HarmonyOS**.
    - **OTHERS**.
    - **REST API**.
    - **ServiceStage**.
    - **Website**.
    - **Graphical user interface**.
    **Default value:**
    N/A.
  --project_id
    optional    string    query    **Definition**
    You can call the API used to [[query project list](https://support.huaweicloud.com/en-us/api-projectman/ListProjectsV4.html)](tag:hws)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[query project list](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the unique 32-character UUID of the project.
    **Constraints**
    If this parameter is not left blank, only the template repository that meets the search criteria in the current project is returned.
    **Range**
    A string that can contain 32 characters.
    **Range**
    N/A
  --search
    optional    string    query    **Definition:**
    Search keyword. Templates are searched by template repository title.
    **Constraints:**
    N/A.
    **Value range:**
    0 to 50 characters.
    **Default value:**
    N/A.
```

## Examples

1. Run `hcloud CodeArtsRepo ListRepositoryTemplates/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepositoryTemplates/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "date_order": "value",
    "enter_type": "value",
    "language": "value",
    "limit": 1,
    "offset": 1,
    "pipeline": "value",
    "platform": "value",
    "project_id": "value",
    "search": "value",
    "type": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListRepositoryTemplates/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "brief_introduction": "A Hello World applet compiled based on Spring boot",
    "created_at": "2021-06-07T13:18:38Z",
    "creator_name": "CodeArts",
    "description": "A Hello World applet compiled based on Spring boot",
    "https_url": "https://example.com/demo_group_name/javaWebDemo.git",
    "language": "Java",
    "liked_times": 0,
    "name": "Java Web Demo",
    "repository_id": 10015,
    "repository_name": "javaWebDemo",
    "system": true,
    "tags": [
      "Java",
      "Website.",
      "SupportPipeline"
    ],
    "used_times": 2976
  }
]
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "DEV-23-50527",
  "error_msg": "The repository does not exist or has been deleted."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
