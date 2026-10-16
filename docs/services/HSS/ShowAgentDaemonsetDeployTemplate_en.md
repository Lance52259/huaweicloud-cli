# ShowAgentDaemonsetDeployTemplate

This API is used to obtain the deployment template, which provides parameters for daemonset installation.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/kubernetes/template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ShowAgentDaemonsetDeployTemplate --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_default
    boolean    Whether the template is a default template
  runtime_info.[N].runtime_name
    string    Runtime name. Its value can be:
      - crio_endpoint: CRIO
      - containerd_endpoint: Containerd
      - docker_endpoint: Docker
      - isulad_endpoint: Isulad
      - podman_endpoint: Podman
  runtime_info.[N].runtime_path
    string    Runtime path
  schedule_info.node_selector.[N]
    array<string>    Node selector
  schedule_info.pod_tolerances.[N]
    array<string>    Pod tolerance
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_default": true,
  "runtime_info": [
    {
      "runtime_name": "crio_endpoint",
      "runtime_path": "/var/run/crio/crio.sock"
    },
    {
      "runtime_name": "containerd_endpoint",
      "runtime_path": "/var/run/containerd/containerd.sock"
    },
    {
      "runtime_name": "docker_endpoint",
      "runtime_path": "/var/run/docker.sock"
    },
    {
      "runtime_name": "podman_endpoint",
      "runtime_path": "/var/run/podman/podman.sock"
    },
    {
      "runtime_name": "isulad_endpoint",
      "runtime_path": "/var/run/isulad.sock"
    }
  ],
  "schedule_info": {}
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
