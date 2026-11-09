# RotateClusterCredentials

This API is used to rotate certificates of a specified cluster.

> Only clusters of version 1.15.11 or later are supported.
> After the operation is complete, the validity period of the certificate of the user cluster component will be renewed for five years.


- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/rotatecredentials`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --component
    required    string    body    **Definition**
    Name of the component to be rotated.
    **Constraints**
    N/A
    **Range**
    - all: Rotate CCE cluster certificates.
    - service-account-controller: rotates ServiceAccount token certificates.
    - custom: rotates a user's own certificate. If this parameter is specified, certContent must also be specified.
    
    **Default Value**
    N/A
  --certContent.ca
    optional    string    body    X509 CA certificate (Base64-encoded) configured in authenticating_proxy mode. This field is mandatory when the cluster authentication mode is **authenticating_proxy**.
    
    
    Maximum size: 1 MB
  --certContent.cert
    optional    string    body    Client certificate issued by the X509 CA certificate configured in authenticating_proxy mode, which is used for authentication from kube-apiserver to the extended API server. (The value must be Base64-encoded.) This field is mandatory when the cluster authentication mode is **authenticating_proxy**.
  --certContent.privateKey
    optional    string    body    Private key of the client certificate issued by the X509 CA certificate configured in authenticating_proxy mode, which is used for authentication from kube-apiserver to the extended API server. The private key used by the Kubernetes cluster does not support password encryption. Use an unencrypted private key. (The value must be Base64-encoded.) This field is mandatory when the cluster authentication mode is **authenticating_proxy**.
  --certificateExpirationTime
    optional    integer    body    **Definition**
    Retention period of the old certificate used to verify the ServiceAccount token signature after the certificate is rotated.
    To ensure that the ServiceAccount token issued based on the old certificate can pass the signature verification after the certificate is rotated, CCE retains the old certificate for a period of time. The rules are as follows:
    - During the first rotation, CCE retains the certificate generated during cluster creation.
    - From the second rotation, CCE retains the old certificate for a period of time (24 hours by default). You can set the retention period through the current parameter.
    
    **Constraints**
    N/A
    **Range**
    0-8784 (hours)
    **Default Value**
    24 (hours)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE RotateClusterCredentials/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE RotateClusterCredentials/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "certContent": {
      "ca": "string",
      "cert": "string",
      "privateKey": "string"
    },
    "certificateExpirationTime": 0,
    "component": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE RotateClusterCredentials/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobid
    string    **Definition** 
    ID returned after a job is submitted. This ID can be used to query the execution of the job. 
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobid": "2ec9b78d-9368-46f3-8f29-d1a95622a568"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
