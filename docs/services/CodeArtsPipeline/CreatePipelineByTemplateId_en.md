# CreatePipelineByTemplateId

Creating a Pipeline Using a Template

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{project_id}}/api/pipeline-templates/{{template_id}}/create-pipeline`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    string    path    The template ID.
  --component_id
    optional    string    query    Component ID
  --is_publish
    required    boolean    body    **Definition:**
    Whether the pipeline is a change-triggered pipeline.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The pipeline is a change-triggered pipeline.
    - **false**: The pipeline is not a change-triggered pipeline.
    **Default value**:
    N/A
  --name
    required    string    body    **Parameter description**:
    Pipeline name.
    **Constraints**:
    None.
    **Value range**:
    The value can contain only letters, digits, hyphens (-), and underscores (_). The length is 1128 characters.
    **Default value**:
    None.
  --confidentiality_code
    optional    string    body    **Definition:**
    Pipeline confidentiality level code. Not applicable in non-confidential scenarios.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --description
    optional    string    body    **Parameter description**:
    Pipeline description.
    **Constraints**:
    N/A
    **Value range**:
    Max. 1024 characters.
    **Default value**:
    N/A
  --security_level
    optional    integer    body    **Definition:**
    Confidentiality level of the pipeline. This parameter is required in confidential scenarios; not applicable in non-confidential scenarios.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --sources.[N].params.alias
    optional    string    body    **Definition:**
    Code repository alias.
    **Constraints**:
    N/A
    **Value range**:
    Enter a maximum of 128 characters. Only letters, digits, and underscores (_) are supported.
    **Default value**:
    N/A
  --sources.[N].params.codehub_id
    optional    string    body    **Parameter description**:
    CodeArts Repo code repository ID.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.default_branch
    optional    string    body    **Parameter description**:
    Default branch.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.endpoint_id
    optional    string    body    **Parameter description**:
    Code source endpoint ID.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.git_type
    optional    string    body    **Definition:**
    Code repository type.
    **Constraints**:
    N/A
    **Value range**:
    - **CodeArts Repo**.
    - **Gitee**.
    - **GitHub**.
    - **GitCode**.
    - **GitLab**.
    **Default value**:
    N/A
  --sources.[N].params.git_url
    optional    string    body    **Parameter description**:
    HTTPS address of the Git repository, for example, https://example.com/CloudPipelinezycs00001/2000.git.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.repo_name
    optional    string    body    **Parameter description**:
    Pipeline source name.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.ssh_git_url
    optional    string    body    **Parameter description**:
    ssh_git address, for example, https://example.com/CloudPipelinezycs00001/2000.git.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.web_url
    optional    string    body    **Parameter description**:
    Web page URL.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].type
    optional    string    body    **Definition:**
    Pipeline source type. Currently, **code** and **artifact** are supported.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --variables.[N].description
    optional    string    body    **Definition:**
    Parameter description.
    **Constraints**:
    N/A
    **Value range**:
    Max. 512 characters.
    **Default value**:
    N/A
  --variables.[N].is_reset
    optional    boolean    body    **Definition:**
    Whether to reset. If the auto-increment parameter is edited, the edited value is used. Otherwise, the last digit increases.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: Use the edited parameter value.
    - **false**: Use the auto-increment parameter.
    **Default value**:
    **false**.
  --variables.[N].is_runtime
    optional    boolean    body    **Definition:**
    Whether a parameter can be set at runtime.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The parameter can be set at runtime.
    - **false**: The parameter cannot be set at runtime.
    **Default value**:
    **false**.
  --variables.[N].is_secret
    optional    boolean    body    **Definition:**
    Private parameter or not.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The parameter is private.
    - **false**: The parameter is not private.
    **Default value**:
    **false**.
  --variables.[N].latest_value
    optional    string    body    **Definition:**
    Value of the parameter in the last run.
    **Constraints**:
    N/A
    **Value range**:
    Max. 8,192 characters.
    **Default value**:
    N/A
  --variables.[N].limits.[N]
    optional    array<string>    body    **Parameter description**:
    List of enumerated values.
    **Constraints**:
    None.
    **Value range**:
    Up to 1,024 characters.
    **Default value**:
    None.
  --variables.[N].name
    optional    string    body    **Parameter description**:
    Parameter name.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --variables.[N].sequence
    optional    integer    body    **Parameter description**:
    Parameter sequence number, which starts from 1 and increases in ascending order.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --variables.[N].type
    optional    string    body    **Definition:**
    Parameter type.
    **Constraints**:
    N/A
    **Value range**:
    - **autoIncrement**: auto-increment parameter.
    - **enum**: enumerated parameter.
    - **string**: string parameter.
    **Default value**:
    N/A
  --variables.[N].value
    optional    string    body    **Parameter description**:
    Parameter value.
    **Constraints**:
    N/A
    **Value range**:
    Max. 8192 characters.
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline CreatePipelineByTemplateId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline CreatePipelineByTemplateId --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "confidentiality_code": "value",
    "description": "value",
    "is_publish": true,
    "name": "value",
    "security_level": 1,
    "sources": [
      {
        "params": {
          "alias": "",
          "codehub_id": 2111694089,
          "default_branch": "master",
          "endpoint_id": "",
          "git_type": "codehub",
          "git_url": "https://example.com/UnionSdkcsxm-wd00001/demo.git",
          "repo_name": "demo",
          "ssh_git_url": "git@example.com:UnionSdkcsxm-wd00001/demo.git",
          "web_url": ""
        },
        "type": "code"
      }
    ],
    "variables": [
      {
        "description": "value",
        "is_reset": true,
        "is_runtime": true,
        "is_secret": true,
        "latest_value": "value",
        "limits": [
          {}
        ],
        "name": "value",
        "sequence": 1,
        "type": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "template_id": "value"
  },
  "query": {
    "component_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline CreatePipelineByTemplateId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pipeline_id": "ad6b7f66283a45be9c1f82b06c831e59"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
