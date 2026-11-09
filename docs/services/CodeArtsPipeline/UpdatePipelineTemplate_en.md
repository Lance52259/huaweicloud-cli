# UpdatePipelineTemplate

Updating a Pipeline Template

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `PUT /v5/{{tenant_id}}/api/pipeline-templates/{{template_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --template_id
    required    string    path    Template ID
  --tenant_id
    required    string    path    Tenant ID
  --definition
    required    string    body    **Definition:**
    Template orchestration JSON file, including stages.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --domain_id
    required    string    body    **Definition:**
    Tenant ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  --is_show_source
    required    boolean    body    **Definition:**
    Whether to display the pipeline source.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: Display the pipeline source.
    - **false**: Do not display the pipeline source.
    **Default value**:
    N/A
  --is_system
    required    boolean    body    **Definition:**
    Whether the template is a system template.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The template is a system template.
    - **false**: The template is not a system template.
    **Default value**:
    N/A
  --language
    required    string    body    **Definition:**
    Template language.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --name
    required    string    body    **Definition:**
    Template name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --description
    optional    string    body    **Definition:**
    Template description.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --manifest_version
    optional    string    body    **Definition:**
    Manifest version of the template.
    **Constraints**:
    N/A
    **Value range**:
    - **3.0**: CLASSIC version.
    - **2.0.0**: YAML version.
    - **4.0**: PAC version.
    - **5.0**: DATAOPS version.
    - **6.0**: GITCODE_ACTIONS_NEW version.
    **Default value**:
    3.0.
  --variables.[N].description
    optional    string    body    **Parameter description**:
    Parameter description.
    **Constraints**:
    None.
    **Value range**:
    Up to 1024 characters.
    **Default value**:
    None.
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
    optional    array<object>    body    **Parameter description**:
    List of enumerated values.
    **Constraints**:
    None.
    **Value range**:
    Up to 1,024 characters.
    **Default value**:
    None.
  --variables.[N].name
    optional    string    body    **Definition:**
    Custom parameter name.
    **Constraints**:
    N/A
    **Value range**:
    Enter a maximum of 128 characters. Only letters, digits, and underscores (_) are supported.
    **Default value**:
    N/A
  --variables.[N].pipeline_id
    optional    string    body    **Definition**:
    Pipeline ID. Obtain the ID by calling the API for [querying pipelines](ListPipelines.xml). **pipelines.pipelineId** indicates the pipeline ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  --variables.[N].runtime_value
    optional    string    body    **Definition:**
    Input value of a parameter when the pipeline is executed.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --variables.[N].sequence
    optional    integer    body    **Parameter description**:
    Parameter sequence number, which starts from **1**.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --variables.[N].type
    optional    string    body    **Definition:**
    Custom parameter type.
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
    Default value of a custom parameter.
    **Constraints**:
    None.
    **Value range**:
    Up to 8192 characters.
    **Default value**:
    None.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline UpdatePipelineTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline UpdatePipelineTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "definition": {
      "stages": [
        {
          "depends_on": [],
          "identifier": "0",
          "jobs": [
            {
              "depends_on": [],
              "exec_type": "OCTOPUS_JOB",
              "identifier": "166860727889079917574-5000-49bf-bf32-6ebe3ab1a18c",
              "name": "Pipeline Template Building Plug-in (Test Version)",
              "sequence": 0,
              "stage_id": 1668607272883,
              "steps": [
                {
                  "business_type": "Build",
                  "identifier": "16686072762781248b5d3-ff81-4f94-a2de-779834047365",
                  "inputs": [
                    {
                      "encrypt": false,
                      "key": "orgName",
                      "value": "org"
                    },
                    {
                      "encrypt": false,
                      "key": "pipelineNumber",
                      "value": "v1.0.0"
                    },
                    {
                      "encrypt": false,
                      "key": "imageName",
                      "value": "demo"
                    },
                    {
                      "encrypt": false,
                      "key": "is_build_in",
                      "value": "system"
                    },
                    {
                      "encrypt": false,
                      "key": "module_or_template_id",
                      "value": "00055"
                    }
                  ],
                  "multi_step_editable": 1,
                  "name": "Pipeline Template Building Plug-in (Test Version)",
                  "runtime_attribution": "agent",
                  "sequence": 0,
                  "task": "test_build_template@0.0.2"
                }
              ],
              "timeout": "",
              "timeout_unit": ""
            }
          ],
          "name": "Stage_1",
          "post": null,
          "pre": [
            {
              "task": "official_devcloud_autoTrigger@0.0.1"
            }
          ],
          "run_always": false,
          "sequence": "0"
        }
      ]
    },
    "description": "",
    "domain_id": "string",
    "is_show_source": true,
    "is_system": false,
    "language": "",
    "manifest_version": "3.0",
    "name": "Creating a Pipeline Template-2022111622112",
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
        "pipeline_id": "value",
        "runtime_value": "value",
        "sequence": 1,
        "type": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "template_id": "value",
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline UpdatePipelineTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "templateId": "ad8a26f8b19a4b83a8d92eb733b65476"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
