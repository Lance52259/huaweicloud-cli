# ShowAutoSearchYamlTemplatesInfo

This API is used to obtain information about the YAML template of an auto search job.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/autosearch/yaml-templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ModelArts ShowAutoSearchYamlTemplatesInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  yaml_templates.[N].algorithm_type_en
    string    AutoSearch algorithm type, which is described in English.
  yaml_templates.[N].algorithm_type_zh
    string    AutoSearch algorithm type[ (Chinese description)](tag: hc, hk)
  yaml_templates.[N].algorithm_names.[N]
    array<string>    Names of all algorithms of this type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "yaml_templates": [
    {
      "algorithm_names": [
        "Anneal",
        "Bayes",
        "DragonFly",
        "FixNorm",
        "GridSearch",
        "TPE"
      ],
      "algorithm_type_en": "hpo",
      "algorithm_type_zh": "algorithm_type_zh to translate"
    },
    {
      "algorithm_names": [
        "AutoBSS",
        "AutoEvo",
        "AutoTopo",
        "MBNAS"
      ],
      "algorithm_type_en": "nas",
      "algorithm_type_zh": "algorithm_type_zh to translate"
    },
    {
      "algorithm_names": [
        "AdvAutoAugment",
        "AutoAugment"
      ],
      "algorithm_type_en": "augment",
      "algorithm_type_zh": "algorithm_type_zh to translate"
    },
    {
      "algorithm_names": [
        "AutoCompress"
      ],
      "algorithm_type_en": "compression",
      "algorithm_type_zh": "algorithm_type_zh to translate"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
