# ShowCcspClusterList

This API is used to query the cryptographic service cluster list.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/cluster`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of returned records. The default value is **10**.
  --name
    optional    string    query    Cluster name.
  --offset
    optional    integer    query    Index position. The query starts from the next data record specified by **offset**. The default value is **0**.
  --service_type
    optional    string    query    Service to which the cluster belongs.
    - **ENCRYPT_DECRYPT**: encryption and decryption service
    - **SIGN_VERIFY**: signature and verification service
    - **KMS**: Key Management Service (KMS)
    - **TIMESTAMP**: timestamp service
    - **COLLA_SIGN**: collaborative signature service
    - **OTP**: one-time password (OTP) service
    - **DB_ENCRYPT**: database encryption service
    - **FILE_ENCRYPT**: file encryption service
    - **TIMESTAMP**: timestamp service
    - **DIGIT_SEAL**: digital signature service
    - **SSL_VPN**: SSL VPN service
  --sort_dir
    optional    string    query    Sorting direction, which can be:
    - **DESC**: descending order (default)
    - **ASC**: ascending order
  --sort_key
    optional    string    query    Sorting attribute, which can be:
    - **create_time**: Time when the cluster was created (default)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS ShowCcspClusterList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowCcspClusterList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS ShowCcspClusterList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Number of clusters that meet the conditions.
  result.[N].task_id
    string    Job ID.
  result.[N].project_id
    string    Project ID.
  result.[N].domain_id
    string    Account ID.
  result.[N].task_details.[N]
    array<object>    Task details.
  result.[N].ccsp_id
    string    CCSP cluster ID.
  result.[N].distributed_type
    string    Distribution type.
  result.[N].cluster_id
    string    Cluster ID.
  result.[N].cluster_name
    string    Cluster name.
  result.[N].service_type
    string    Service to which the cluster belongs.
  result.[N].type
    string    Cluster type, which can be:
    - **SHARED**: shared application
    - **EXCLUSIVE**: exclusive application
  result.[N].instance_num
    integer    Number of service instances in the cluster.
  result.[N].status
    string    Cluster status.
  result.[N].progress_info
    string    Progress information.
  result.[N].vsm_num
    integer    Number of VSM instances used by the cluster.
  result.[N].create_time
    integer    UNIX timestamp when the cluster is created, in ms.
  result.[N].shared_ccsp
    boolean    Whether CCSP is shared.
  result.[N].enterprise_project_id
    string    Enterprise project ID.
  result.[N].az
    string    az
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "az": null,
      "ccsp_id": "496745abc7dd44cda0d6af64555c750c",
      "cluster_id": "f05e0ae4b4bb442c82d4b8a0f16c4f84",
      "cluster_name": "fvgbhnm",
      "create_time": 1752826659000,
      "distributed_type": "NORMAL",
      "domain_id": "3bab8e245e854f68af5967c00dd43127",
      "enterprise_project_id": null,
      "instance_num": 1,
      "progress_info": null,
      "project_id": "d4e559b49b3b403da5279723299ed4a6",
      "service_type": "COLLA_SIGN",
      "shared_ccsp": true,
      "status": "RUNNING",
      "task_details": null,
      "task_id": "e864d1df-ed0f-4b99-b01a-045802ce40a0",
      "type": "EXCLUSIVE",
      "vsm_num": 1
    },
    {
      "az": null,
      "ccsp_id": "496745abc7dd44cda0d6af64555c750c",
      "cluster_id": "b60526b15c254f64ad165cc438abe75e",
      "cluster_name": "New collaborative signature.",
      "create_time": 1752832663000,
      "distributed_type": "NORMAL",
      "domain_id": "3bab8e245e854f68af5967c00dd43127",
      "enterprise_project_id": null,
      "instance_num": 1,
      "progress_info": null,
      "project_id": "d4e559b49b3b403da5279723299ed4a6",
      "service_type": "COLLA_SIGN",
      "shared_ccsp": true,
      "status": "RUNNING",
      "task_details": null,
      "task_id": "88018a11-7db3-45dc-acc2-301db3347e3e",
      "type": "EXCLUSIVE",
      "vsm_num": 1
    }
  ],
  "total_num": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
