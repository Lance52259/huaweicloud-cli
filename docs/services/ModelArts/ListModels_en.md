# ListModels

This API is used to query the AI application list based on different search parameters.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/models`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    string    query    Description. Fuzzy match is supported.
  --exact_match
    optional    string    query    Whether to escape underscores (_). If a model name contains underscores (_), set this parameter to **true** to ensure that the query operation can be performed properly. By default, this parameter is left blank.
  --limit
    optional    integer    query    Maximum number of records returned on each page. Default value: **1000**
  --model_name
    optional    string    query    Model name. Fuzzy match is supported. If a model name contains an underscore (_), add the **exact_match** parameter to the request and set the parameter value to **true** because the underscore needs to be escaped. This ensures that the query operation can be performed properly.
  --model_status
    optional    string    query    Model status. You can obtain models based on model statuses. Options: 
    - **publishing**: The model is being published. 
    - **published**: The model has been published. 
    - **failed**: Publishing the model failed. 
    - **building**: The image is being created. 
    - **building_failed**: Creating an image failed.
  --model_type
    optional    string    query    Model type. The models of this type are queried. model_type and not_model_type are mutually exclusive and cannot co-exist. The value can be TensorFlow, PyTorch, MindSpore, Image, Custom or Template.
  --model_version
    optional    string    query    Model version The format is Digit:Digit:Digit, where Digit is a one-digit or two-digit positive integer. Note that the version number cannot start with 0, for example, 01.01.01.
  --not_model_type
    optional    string    query    Model type, which is used for obtaining models of types except for this type The value can be TensorFlow, PyTorch, MindSpore, Image, Custom or Template.
  --offset
    optional    integer    query    Index of the query page, which defaults to **0**
  --order
    optional    string    query    Sorting order. Enums:
    - **asc**: ascending order
    - **desc**: descending order (default value)
  --sort_by
    optional    string    query    Sorting field. Enums:
    - **create_at**: time when an AI application is created (default value)
    - **model_version**: AI application version
    - **model_size**: AI application size
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListModels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListModels --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "exact_match": "value",
    "limit": 1,
    "model_name": "value",
    "model_status": "value",
    "model_type": "value",
    "model_version": "value",
    "not_model_type": "value",
    "offset": 1,
    "order": "value",
    "sort_by": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  models.[N].owner
    string    User ID of the tenant to which a model belongs
  models.[N].model_version
    string    Model version
  models.[N].model_type
    string    Model type
  models.[N].description
    string    Model description
  models.[N].project
    string    Project ID of the tenant to which a model belongs
  models.[N].source_type
    string    Model source type. This parameter is valid and its value is **auto** only if the model is deployed using ExeML.
  models.[N].model_id
    string    Model ID
  models.[N].model_source
    string    Model source. Options: 
    - **auto**: ExeML
    - **algos**: built-in algorithm
    - **custom**: custom model
  models.[N].install_type.[N]
    array<string>    Deployment types supported by a model
  models.[N].model_size
    integer    Model size, in bytes
  models.[N].workspace_id
    string    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
  models.[N].model_status
    string    Model status
  models.[N].market_flag
    boolean    Whether a model is subscribed from AI Gallery
  models.[N].tunable
    boolean    Whether a model can be tuned. **true** indicates that the model can be tuned, and **false** indicates not.
  models.[N].model_name
    string    Model name
  models.[N].create_at
    integer    Time when a model is created, in milliseconds calculated from 1970.1.1 0:0:0 UTC.
  models.[N].publishable_flag
    boolean    Whether a model can be published to AI Gallery
  models.[N].source_copy
    string    Whether to enable image replication. This parameter is valid only when **model_type** is set to **Image**.
    
    - **true**: Image replication is enabled. After this function is enabled, AI applications cannot be rapidly created, and modifying or deleting an image in the SWR source directory will not affect service deployment.
    - **false**: Image replication is not enabled. After this function is disabled, AI applications can be rapidly created, but modifying or deleting an image in the SWR source directory will affect service deployment.
    If this parameter is not configured, image replication is enabled by default.
  models.[N].tenant
    string    Account ID of the tenant to which a model belongs
  models.[N].subscription_id
    string    Model subscription ID
  models.[N].extra
    string    Extended parameter
  models.[N].specification.min_cpu
    string    Minimal CPU specifications
  models.[N].specification.min_gpu
    string    Minimal GPU specifications
  models.[N].specification.min_memory
    string    Minimum memory
  models.[N].specification.min_ascend
    string    Minimal Ascend specifications
  total_count
    integer    Total number of models that meet the search criteria when no paging is performed
  count
    integer    Total number of models that meet the search criteria
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "models": [
    {
      "create_at": 1533041553000,
      "description": "mnist model",
      "model_id": "10eb0091-887f-4839-9929-cbc884f1e20e",
      "model_name": "mnist",
      "model_size": 5012312,
      "model_type": "tensorflow",
      "model_version": "1.0.0",
      "owner": "6d28e85aa78b4e1a9b4bd83501bcd4a1",
      "project": "d04c10db1f264cfeb1966deff1a3527c",
      "specification": {},
      "tenant": "6d28e85aa78b4e1a9b4bd83501bcd4a1",
      "workspace_id": "0"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
