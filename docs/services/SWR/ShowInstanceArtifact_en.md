# ShowInstanceArtifact

Get artifact details

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/artifacts/{{reference}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise repository instance ID
  --namespace_name
    required    string    path    Namespace name
  --reference
    required    string    path    Artifact digest
  --repository_name
    required    string    path    Artifact name
  --with_scan_overview
    optional    boolean    query    Whether the artifact scan overview is returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ShowInstanceArtifact --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ShowInstanceArtifact --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value",
    "reference": "value",
    "repository_name": "value"
  },
  "query": {
    "with_scan_overview": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ShowInstanceArtifact --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  digest
    string    Artifact digest
  id
    integer    Artifact ID
  repository_id
    integer    Repository ID
  repository_name
    string    Repository name
  type
    string    Artifact type
  namespace_id
    integer    Namespace ID
  media_type
    string    Artifact MIME type
  manifest_media_type
    string    Artifact metadata MIME type
  pull_time
    string    Last pull time
  push_time
    string    Last push time
  size
    integer    Artifact size, unit: Byte
  tags.[N].id
    integer    Tag ID
  tags.[N].repository_id
    integer    Artifact repository ID
  tags.[N].artifact_id
    integer    Artifact version ID
  tags.[N].name
    string    Tag name
  tags.[N].push_time
    string    Tag push time
  tags.[N].pull_time
    string    Tag pull time
  extra_attrs.{*}
    object    Additional attributes of the artifact, such as the build time (created), supported operating system (os), and supported CPU architecture (architecture).
  references.[N].parent_id
    integer    ID of the parent artifact.
  references.[N].child_id
    integer    ID of the child artifact.
  references.[N].child_digest
    string    Digest of the child artifact.
  references.[N].platform.architecture
    string    CPU architecture applicable to the artifact.
  references.[N].platform.os
    string    Operating system applicable to the artifact.
  references.[N].platform.os.version
    string    Operating system version applicable to the artifact.
  references.[N].platform.os.features.[N]
    array<string>    Operating system features applicable to the artifact.
  references.[N].platform.variant
    string    A variant within the same CPU series. For example, Intel i5-13400 and i5-13600 are different variants of the same generation.
  scan_overview.{*}.report_id
    string    Report ID.
  scan_overview.{*}.scan_status
    string    Artifact scan status. The options are Pending (waiting for scan), Running (scanning), Error (scan failed), and Success (scan succeeded).
  scan_overview.{*}.severity
    string    Overall severity in the artifact scan report. The options are None (no scores), Low (low risk), Medium (medium risk), High (high risk), Critical (critical), and Security (secure).
  scan_overview.{*}.duration
    integer    The number of seconds spent on generating a report.
  scan_overview.{*}.summary.total
    integer    Total number of detected vulnerabilities.
  scan_overview.{*}.summary.fixable
    integer    Number of vulnerabilities that can be fixed.
  scan_overview.{*}.summary.summary.{*}
    integer    Number of vulnerabilities by severity.
  scan_overview.{*}.start_time
    string    Start time of generating a report.
  scan_overview.{*}.end_time
    string    End time of generating a report.
  scan_overview.{*}.complete_percent
    integer    Completion percentage of a scan. The value ranges from 0 to 100.
  scan_overview.{*}.scanner.name
    string    Scanner name.
  scan_overview.{*}.scanner.vendor
    string    Scanner provider.
  scan_overview.{*}.scanner.version
    string    Scanner version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "digest": "sha256:d086845138397686ea70e11f069031370534dcc1617d02ae9b501504f91af50a",
  "id": 448,
  "manifest_media_type": "application/vnd.docker.distribution.manifest.v2+json",
  "media_type": "application/vnd.docker.container.image.v1+json",
  "namespace_id": 1,
  "pull_time": "2022-11-12T00:53:48.696Z",
  "push_time": "2022-11-03T10:20:23.753Z",
  "repository_id": 49,
  "repository_name": "namespace/repo-name",
  "scan_overview": {
    "application/vnd.security.vulnerability.report; version=1.1": {
      "duration": 10,
      "report_id": "12345",
      "scan_status": "Success",
      "severity": "High",
      "summary": {
        "fixable": 3,
        "total": 5
      }
    }
  },
  "size": 127999644,
  "tags": [
    {
      "artifact_id": 448,
      "id": 352,
      "name": "v1.0.3.test1",
      "pull_time": "2022-11-12T00:53:48.696Z",
      "push_time": "2022-11-03T10:20:23.870Z",
      "repository_id": 49
    }
  ],
  "type": "IMAGE"
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
