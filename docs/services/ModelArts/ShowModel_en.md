# ShowModel

This API is used to query details about an AI application based on the AI application ID.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/models/{{model_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --model_id
    required    string    path    Model ID, which can be obtained from the response body when an AI application is created. You can also obtain the AI applications owned by the current user by calling the API for querying the AI application list. The model_id field indicates the model ID.
```

## Examples

```bash
hcloud ModelArts ShowModel --cli-profile=profileName --project_id=value --model_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  model_version
    string    Model version
  source_job_version
    string    Version of the source training job
  source_location
    string    OBS path where the model is located or the template address of the SWR image
  source_job_id
    string    ID of the source training job
  source_copy
    string    Whether to enable image replication. This parameter is valid only when **model_type** is set to **Image**.
    - **true**: Default value, indicating that image replication is enabled. After this function is enabled, AI applications cannot be rapidly created, and modifying or deleting an image in the SWR source directory will not affect service deployment. 
    - **false**: Image replication is not enabled. After this function is disabled, AI applications can be rapidly created, but modifying or deleting an image in the SWR source directory will affect service deployment.
  description
    string    Model description
  project
    string    Project ID of the tenant to which a model belongs
  workspace_id
    string    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
  model_algorithm
    string    Model algorithm type, which can be **predict_analysis**, **object_detection**, or **image_classification**
  model_name
    string    Model name
  tenant
    string    Account ID of the tenant to which a model belongs
  model_docs.[N].doc_url
    string    HTTP(S) link of the document
  model_docs.[N].doc_name
    string    Document name, which must start with a letter.[ Enter 1 to 48 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.](tag:hc,hk)
  owner
    string    ID of the tenant to which a model belongs
  execution_code
    string    OBS path for storing the execution code. The name of the execution code file is consistently to be **customize_service.py**.
  schema_doc
    string    Download address of the model schema file
  image_address
    string    Image path generated after model packaging
  output_params.[N].protocol
    string    Request protocol, for example, **http**.
  output_params.[N].url
    string    API URL
  output_params.[N].min
    number    Minimum value of a numeric parameter.
  output_params.[N].method
    string    Request method, for example, **post**.
  output_params.[N].max
    number    Maximum value of a numeric parameter.
  output_params.[N].param_desc
    string    Parameter description.
  output_params.[N].param_name
    string    Parameter name.
  output_params.[N].param_type
    string    Parameter type.
  health.protocol
    string    Request protocol of the health check API. Only HTTP is supported.
  health.initial_delay_seconds
    string    After an instance is started, a health check starts after the time configured in **initial_delay_seconds** expires.
  health.timeout_seconds
    string    Health check timeout.
  health.url
    string    URL of a health check API.
  runtime
    string    Model runtime environment
  model_metrics
    string    Model precision
  source_type
    string    Model source type. This parameter is valid and its value is **auto** only if the model is deployed using ExeML.
  model_type
    string    Model type. The value is TensorFlow/Image/PyTorch/Template/MindSpore.
  model_id
    string    Model ID
  dependencies.[N].installer
    string    Installation mode. Only pip is supported.
  dependencies.[N].packages.[N].package_version
    string    Version of a dependency package. If this parameter is left blank, the latest version is installed by default. [Chinese characters and special characters (&!'"<>=) are not allowed.](tag:hc,hk)
  dependencies.[N].packages.[N].package_name
    string    Name of a dependency package. Ensure that the package name is correct and available. [Chinese characters and special characters (&!'"<>=) are not allowed.](tag:hc,hk)
  dependencies.[N].packages.[N].restraint
    string    Version restriction. This parameter is mandatory only when package_version exists. The options are as follows:
    - EXACT: The version is the same as the specified version.
    - ATLEAST: The version is not earlier than the specified version.
    - ATMOST: not later than the specified version.
  model_size
    integer    Model size, in bytes
  model_status
    string    Model status
  apis
    string    All input and output apis parameter information of a model, which is obtained from the model preview
  model_source
    string    Model source. Options:
    - auto: ExeML
    - algos: preset algorithm
    - custom: customized
  tunable
    boolean    Whether a model can be tuned. Options:
    - true: Supported.
    - false: Not supported.
  market_flag
    boolean    Whether a model is subscribed from the marketplace. Options:
    - true: from the market
    - false: no
  publishable_flag
    boolean    Whether a model can be published to the marketplace. Options:
    - true: The product can be released to the market.
    - false: The product cannot be released to the marketplace.
  model_labels.[N]
    array<string>    Model label array
  labels_map.{*}
    string    Model label map. The key is consistently to be **labels**, and the value is the model label array.
  install_type.[N]
    array<string>    Supported service type for deployment
  config
    string    Model configurations. Probe configurations include health, readiness_health, and startup_health.
  specification.min_cpu
    string    Minimal CPU specifications
  specification.min_gpu
    string    Minimal GPU specifications
  specification.min_memory
    string    Minimum memory
  specification.min_ascend
    string    Minimal Ascend specifications
  input_params.[N].protocol
    string    Request protocol, for example, **http**.
  input_params.[N].url
    string    API URL
  input_params.[N].min
    number    Minimum value of a numeric parameter.
  input_params.[N].method
    string    Request method, for example, **post**.
  input_params.[N].max
    number    Maximum value of a numeric parameter.
  input_params.[N].param_desc
    string    Parameter description.
  input_params.[N].param_name
    string    Parameter name.
  input_params.[N].param_type
    string    Parameter type.
  create_at
    integer    Time when a model is created, in milliseconds calculated from 1970.1.1 0:0:0 UTC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apis": "[{\"protocol\":\"http\",\"method\":\"post\",\"url\":\"/\",\"input_params\":{\"type\":\"object\",\"properties\":{\"data\":{\"type\":\"object\",\"properties\":{\"req_data\":{\"items\":[{\"type\":\"object\",\"properties\":{}}],\"type\":\"array\"}}}}},\"output_params\":{\"type\":\"object\",\"properties\":{\"data\":{\"type\":\"object\",\"properties\":{\"resp_data\":{\"type\":\"array\",\"items\":[{\"type\":\"object\",\"properties\":{}}]}}}}}}]",
  "config": "{\"model_algorithm\":\"image_classification\",\"model_source\":\"auto\",\"tunable\":false,\"downloadable_flag\":true,\"algorithm\":\"resnet_v2_50,mobilenet_v1\",\"metrics\":{\"f1\":0.912078373015873,\"recall\":0.9125,\"precision\":0.9340277777777778,\"accuracy\":0.263250724969475},\"model_type\":\"TensorFlow\",\"runtime\":\"tf1.13-python3.6-cpu\",\"apis\":[{\"protocol\":\"https\",\"url\":\"/\",\"method\":\"post\",\"request\":{\"data\":{\"type\":\"object\",\"properties\":{\"images\":{\"type\":\"file\"}}},\"Content-type\":\"multipart/form-data\"},\"response\":{\"data\":{\"type\":\"object\",\"required\":[\"predicted_label\",\"scores\"],\"properties\":{\"predicted_label\":{\"type\":\"string\"},\"scores\":{\"type\":\"array\",\"items\":{\"type\":\"array\",\"minItems\":2,\"maxItems\":2,\"items\":[{\"type\":\"string\"},{\"type\":\"number\"}]}}}},\"Content-type\":\"multipart/form-data\"}}],\"dependencies\":[{\"installer\":\"pip\",\"packages\":[{\"package_name\":\"numpy\",\"package_version\":\"1.17.0\",\"restraint\":\"EXACT\"},{\"package_name\":\"h5py\",\"package_version\":\"2.8.0\",\"restraint\":\"EXACT\"},{\"package_name\":\"Pillow\",\"package_version\":\"5.2.0\",\"restraint\":\"EXACT\"},{\"package_name\":\"scipy\",\"package_version\":\"1.2.1\",\"restraint\":\"EXACT\"},{\"package_name\":\"resampy\",\"package_version\":\"0.2.1\",\"restraint\":\"EXACT\"},{\"package_name\":\"scikit-learn\",\"package_version\":\"0.19.1\",\"restraint\":\"EXACT\"}]}],\"health\":{\"check_method\":\"HTTP\",\"protocol\":\"http\",\"url\":\"/health\",\"period_seconds\":\"5\",\"failure_threshold\":\"10\",\"initial_delay_seconds\":\"12\"},\"readiness_health\":{\"check_method\":\"HTTP\",\"protocol\":\"http\",\"url\":\"/readiness_health\",\"period_seconds\":\"5\",\"failure_threshold\":\"20\",\"initial_delay_seconds\":\"12\"},\"startup_health\":{\"check_method\":\"HTTP\",\"protocol\":\"http\",\"url\":\"/startup_health\",\"period_seconds\":\"5\",\"failure_threshold\":\"10\",\"initial_delay_seconds\":\"12\"}}",
  "dependencies": [
    {
      "installer": "pip",
      "packages": [
        {
          "package_name": "pkg1",
          "package_version": "1.0.1",
          "restraint": "ATLEAST"
        }
      ]
    }
  ],
  "execution_code": "https://testmodel.obs.xxxxx.com/customize_service.py",
  "image_address": "100.125.5.235:20202/models/10eb0091-887f-4839-9929-cbc884f1e20e:1.0.0",
  "input_params": [
    {
      "method": "post",
      "param_desc": "{\"type\":\"object\",\"properties\":{\"req_data\":{\"items\":[{\"type\":\"object\",\"properties\":{}}],\"type\":\"array\"}}}",
      "param_name": "data",
      "param_type": "object",
      "protocol": "http",
      "url": "/"
    }
  ],
  "install_type": [
    "realtime",
    "batch",
    "edge"
  ],
  "labels_map": {
    "labels": []
  },
  "model_id": "10eb0091-887f-4839-9929-cbc884f1e20e",
  "model_labels": [],
  "model_metrics": "{\"f1\":0.52381,\"recall\":0.666667,\"precision\":0.466667,\"accuracy\":0.625}",
  "model_name": "mnist",
  "model_size": 5633481,
  "model_status": "published",
  "model_type": "TensorFlow",
  "model_version": "1.0.0",
  "output_params": [
    {
      "method": "post",
      "param_desc": "{\"type\":\"object\",\"properties\":{\"resp_data\":{\"type\":\"array\",\"items\":[{\"type\":\"object\",\"properties\":{}}]}}}",
      "param_name": "data",
      "param_type": "object",
      "protocol": "http",
      "url": "/"
    }
  ],
  "owner": "6d28e85aa78b4e1a9b4bd83501bcd4a1",
  "project": "d04c10db1f264cfeb1966deff1a3527c",
  "runtime": "python2.7",
  "source_location": "https://models.obs.xxxxx.com/mnist",
  "specification": {},
  "tenant": "6d28e85aa78b4e1a9b4bd83501bcd4a1",
  "workspace_id": "0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
