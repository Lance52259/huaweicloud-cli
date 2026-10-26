# ShowMultiCloudClusterImageCommand

This API is used to obtain the image upload command of a multi-cloud cluster.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/kubernetes/multi-cloud/image-upload-command`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_repo
    required    string    query    Image repository address
  --organization
    required    string    query    Organization name
  --password
    required    string    query    Password
  --username
    required    string    query    User Name
  --plug_type
    optional    string    query    **Definition**
    Plug-in type
    **Constraints**
    N/A
    **Range**
    - docker: Docker plug-in image
    - agent: hostguard image
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowMultiCloudClusterImageCommand --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowMultiCloudClusterImageCommand --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "image_repo": "value",
    "organization": "value",
    "password": "value",
    "plug_type": "value",
    "username": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowMultiCloudClusterImageCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  image_command
    string    Command for uploading an image
  secret_command
    string    Installation credential command
  images_download_url
    string    Image download link
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "image_command": "unzip hss-images.zip \u0026\u0026 docker load \u003c anp-agent-arm64.tar.gz \u0026\u0026\\\r\ndocker login -u nhhh -p agent@2023 hub.docker.com \u0026\u0026\\\r\ndocker load \u003c anp-agent-x86_64.tar.gz \u0026\u0026\\\r\ndocker tag proxy-agent:0.0.27-x86_64 hub.docker.com/ywk-test/anp-agent:${anp-version}.x86_64 \u0026\u0026\\\r\ndocker push hub.docker.com/ywk-test/anp-agent:${anp-version}.x86_64 \u0026\u0026\\\r\ndocker tag proxy-agent:0.0.27-aarch64 hub.docker.com/ywk-test/anp-agent:${anp-version}.arm64 \u0026\u0026\\\r\ndocker push hub.docker.com/ywk-test/anp-agent:${anp-version}.arm64 \u0026\u0026\\\r\ndocker manifest create --insecure hub.docker.com/ywk-test/anp-agent:${anp-version} hub.docker.com/ywk-test/anp-agent:${anp-version}.x86_64 hub.docker.com/ywk-test/anp-agent:${anp-version}.arm64 --amend \u0026\u0026\\\r\ndocker manifest annotate hub.docker.com/ywk-test/anp-agent:${anp-version} hub.docker.com/ywk-test/anp-agent:${anp-version}.x86_64 --os linux --arch amd64 \u0026\u0026\\\r\ndocker manifest annotate hub.docker.com/ywk-test/anp-agent:${anp-version} hub.docker.com/ywk-test/anp-agent:${anp-version}.arm64 --os linux --arch arm64 \u0026\u0026\\\r\ndocker manifest push --insecure hub.docker.com/ywk-test/anp-agent:${anp-version} \u0026\u0026\\\r\ndocker load \u003c hostguard-image-3.2.12.aarch64.tar.gz \u0026\u0026\\\r\ndocker load \u003c hostguard-image-3.2.12.x86_64.tar.gz \u0026\u0026\\\r\ndocker tag registry-cbu.huawei.com/scc_hss_container/hostguard:3.2.12.x86_64 hub.docker.com/ywk-test/hostguard:3.2.12.x86_64 \u0026\u0026\\\r\ndocker push hub.docker.com/ywk-test/hostguard:3.2.12.x86_64 \u0026\u0026\\\r\ndocker tag registry-cbu.huawei.com/scc_hss_container/hostguard:3.2.12.aarch64 hub.docker.com/ywk-test/hostguard:3.2.12.aarch64 \u0026\u0026\\\r\ndocker push hub.docker.com/ywk-test/hostguard:3.2.12.aarch64 \u0026\u0026\\\r\ndocker manifest create --insecure hub.docker.com/ywk-test/hostguard:3.2.12 hub.docker.com/ywk-test/hostguard:3.2.12.x86_64 hub.docker.com/ywk-test/hostguard:3.2.12.aarch64 --amend \u0026\u0026\\\r\ndocker manifest annotate hub.docker.com/ywk-test/hostguard:3.2.12 hub.docker.com/ywk-test/hostguard:3.2.12.x86_64 --os linux --arch amd64 \u0026\u0026\\\r\ndocker manifest annotate hub.docker.com/ywk-test/hostguard:3.2.12 hub.docker.com/ywk-test/hostguard:3.2.12.aarch64 --os linux --arch arm64 \u0026\u0026\\\r\ndocker manifest push --insecure hub.docker.com/ywk-test/hostguard:3.2.12",
  "images_download_url": "https://100.93.1.146:10180/package/rule/anpAgent/hss-images.zip",
  "secret_command": "kubectl --namespace hss create secret docker-registry hss-regcred --docker-server=hub.docker.com --docker-username=nhhh --docker-password=agent@2023"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
