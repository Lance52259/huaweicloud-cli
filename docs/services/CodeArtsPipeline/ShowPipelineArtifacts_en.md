# ShowPipelineArtifacts

Show pipeline artifacts

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/pipeline-runs/{{pipeline_run_id}}/artifacts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipeline_id
    required    string    path    Pipeline ID
  --pipeline_run_id
    required    string    path    Pipeline running instance ID
```

## Examples

```bash
hcloud CodeArtsPipeline ShowPipelineArtifacts --cli-profile=profileName --project_id=value --pipeline_id=value --pipeline_run_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  artifacts
    array    **Definition:**
    Artifact list of a pipeline.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  artifacts.artifact_download_url_with_id
    string    **Definition:**
    Artifact repository download address.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  artifacts.artifact_package_type
    string    **Definition:**
    Artifact package type, for example, JAR.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  artifacts.artifact_type
    string    **Definition:**
    Artifact type.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  artifacts.artifact_uri
    string    **Definition:**
    Path for storing files in the artifact repository.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  artifacts.artifact_version
    string    **Definition:**
    Artifact version.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  artifacts.build_no
    string    **Definition:**
    Build task No.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  artifacts.daily_build_number
    string    **Definition:**
    Build task sequence number.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  artifacts.file_size
    string    **Definition:**
    Artifact size.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  artifacts.hash_code
    array    **Definition:**
    Hash code of the artifact.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  artifacts.hash_code.hash_type
    string    **Definition:**
    Hash algorithm.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  artifacts.hash_code.hash_value
    string    **Definition:**
    Hash value.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  artifacts.job_id
    string    **Definition:**
    Build task ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  artifacts.name
    string    **Definition:**
    Artifact name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  artifacts.project_id
    string    **Definition**:
    Project ID. For details, see [Obtaining a Project ID](pipeline_03_0036.xml).
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  artifacts.upload_target
    string    **Definition:**
    Platform where the artifact is stored.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "artifacts": [
    {
      "artifact_download_url_with_id": "string",
      "artifact_package_type": "jar",
      "artifact_type": "package",
      "artifact_uri": "/ant/20240220.7/",
      "artifact_version": 20240220.7,
      "build_no": 48,
      "daily_build_number": 20240220.7,
      "file_size": "0.90KB",
      "hash_code": [
        {
          "hash_type": "SHA256",
          "hash_value": "4f2b6e58b25b244cdd39328fe02a31d88752fc48eb02a654a62f84138f65f1c6"
        }
      ],
      "job_id": "cb1e636808e240c39ddae15e561187a3",
      "name": "javaAntDemo.jar.jar",
      "project_id": "6ecbc5bac7c8442fb3d2563d53c13582",
      "upload_target": "artifact"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
