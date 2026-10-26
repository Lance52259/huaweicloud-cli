# ListInstanceArtifactVulnerabilities

Querying Vulnerability Information About an Artifact Scan

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/artifacts/{{reference}}/vulnerabilities`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    ID of an SWR Enterprise Edition instance.
  --namespace_name
    required    string    path    Namespace name.
  --reference
    required    string    path    Artifact digest.
  --repository_name
    required    string    path    Repository name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceArtifactVulnerabilities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceArtifactVulnerabilities --skeleton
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
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceArtifactVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  {*}.generated_at
    string    Time when a vulnerability report was generated.
  {*}.severity
    string    Overall severity in the artifact scan report. The options are None (no scores), Low (low risk), Medium (medium risk), High (high risk), Critical (critical), and Security (secure).
  {*}.scanner.name
    string    Scanner name.
  {*}.scanner.vendor
    string    Scanner provider.
  {*}.scanner.version
    string    Scanner version.
  {*}.vulnerabilities.[N].id
    string    Vulnerability ID.
  {*}.vulnerabilities.[N].package
    string    Name of the software package that contains a vulnerability.
  {*}.vulnerabilities.[N].version
    string    Version of the software package that contains a vulnerability.
  {*}.vulnerabilities.[N].fix_version
    string    Version of the software package that fixes a vulnerability.
  {*}.vulnerabilities.[N].severity
    string    Severity of a vulnerability. The options are Low (low risk), Medium (medium risk), High (high risk), and Critical (critical).
  {*}.vulnerabilities.[N].description
    string    Vulnerability description.
  {*}.vulnerabilities.[N].links.[N]
    array<string>    Vulnerability-related links.
  {*}.vulnerabilities.[N].artifact_digests.[N]
    array<string>    Image layers that contain a vulnerability.
  {*}.vulnerabilities.[N].preferred_cvss.score_v3
    number    CVSS3 score of a vulnerability.
  {*}.vulnerabilities.[N].preferred_cvss.score_v2
    number    CVSS2 score of a vulnerability.
  {*}.vulnerabilities.[N].preferred_cvss.vector_v3
    string    CVSS3 attack vector of a vulnerability.
  {*}.vulnerabilities.[N].preferred_cvss.vector_v2
    string    CVSS2 attack vector of a vulnerability.
  {*}.vulnerabilities.[N].cwe_ids.[N]
    array<string>    CWE ID list related to a vulnerability.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application/vnd.security.vulnerability.report; version=1.1": {
    "generated_at": "2025-09-12:06:44:31",
    "scanner": {
      "name": "HSS",
      "vendor": "HSS",
      "version": "v5"
    },
    "severity": "High",
    "vulnerabilities": [
      {
        "artifact_digests": [
          "sha256:a48d150ffd2faf9ea63217a7774a75cd3b4a252413810c2239d1ee257efc9e13"
        ],
        "cwe_ids": [
          ""
        ],
        "description": "Vulnerability in the Java SE, Java SE Embedded product of Oracle Java SE (component: Scripting). Supported versions that are affected are Java SE: 8u241, 11.0.6 and 14; Java SE Embedded: 8u241. Difficult to exploit vulnerability allows unauthenticated attacker with network access via multiple protocols to compromise Java SE, Java SE Embedded. Successful attacks of this vulnerability can result in unauthorized ability to cause a partial denial of service (partial DOS) of Java SE, Java SE Embedded. Note: Applies to client and server deployment of Java. This vulnerability can be exploited through sandboxed Java Web Start applications and sandboxed Java applets. It can also be exploited by supplying data to APIs in the specified Component without using sandboxed Java Web Start applications or sandboxed Java applets, such as through a web service. CVSS 3.0 Base Score 3.7 (Availability impacts). CVSS Vector: (CVSS:3.0/AV:N/AC:H/PR:N/UI:N/S:U/C:N/I:N/A:L).",
        "fix_version": "",
        "id": "CVE-2020-2755",
        "links": [
          "https://security-tracker.debian.org/tracker/DSA-4668-1"
        ],
        "package": "openjdk-8-jre",
        "preferred_cvss": {
          "score_v2": 3.7,
          "score_v3": 3.700000047683716,
          "vector_v2": "",
          "vector_v3": ""
        },
        "severity": "High",
        "version": "8u181-b13-2~deb9u1"
      }
    ]
  }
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
