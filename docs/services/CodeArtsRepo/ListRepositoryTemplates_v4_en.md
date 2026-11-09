# ListRepositoryTemplates

Template repository list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repository-templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListRepositoryTemplates/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepositoryTemplates/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListRepositoryTemplates/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].repository_id
    integer    **Definition:**
    Repository ID.
  [N].name
    string    **Definition:**
    Template repository title.
    **Value range:**
    1 to 50 characters.
  [N].system
    boolean    **Definition**:
    Whether the template is a system template.
    **Value range**:
    - true: system template
    - false: personal template
  [N].tags.[N]
    array<string>    **Definition:**
    Tag list.
    **Value range:**
    N/A.
  [N].description
    string    **Definition:**
    Repository description.
    **Value range:**
    0 to 2,000 characters.
  [N].language
    string    **Definition:**
    Programming language.
    **Value range:**
    0 to 32 characters.
  [N].repository_name
    string    **Definition:**
    Template repository name.
    **Value range:**
    0 to 255 characters.
  [N].brief_introduction
    string    **Definition:**
    Introduction to the template repository.
    **Value range:**
    0 to 32 characters.
  [N].created_at
    string    **Definition:**
    Creation time.
  [N].used_times
    integer    **Definition:**
    Number of times that the template repository is used.
  [N].liked_times
    integer    **Definition:**
    Number of likes of the template repository.
  [N].creator_name
    string    **Definition:**
    Author.
    **Value range:**
    0 to 128 characters.
  [N].https_url
    string    **Definition:**
    Git address of the repository using HTTPS.
    **Value range:**
    Max. 512 characters.
```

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
