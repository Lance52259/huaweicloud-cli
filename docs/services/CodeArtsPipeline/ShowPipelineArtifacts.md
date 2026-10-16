# ShowPipelineArtifacts

查询流水线上的构建产物

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/pipeline-runs/{{pipeline_run_id}}/artifacts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipeline_id
    required    string    path    流水线ID
  --pipeline_run_id
    required    string    path    流水线运行实例ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowPipelineArtifacts --cli-profile=profileName --project_id=value --pipeline_id=value --pipeline_run_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  artifacts
    array    **参数解释**：
    流水线任务产物列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  artifacts.artifact_download_url_with_id
    string    **参数解释**：
    制品仓下载链接。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  artifacts.artifact_package_type
    string    **参数解释**：
    产物包类型，例如jar。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  artifacts.artifact_type
    string    **参数解释**：
    产物类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  artifacts.artifact_uri
    string    **参数解释**：
    制品仓文件存放路径。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  artifacts.artifact_version
    string    **参数解释**：
    产物版本。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  artifacts.build_no
    string    **参数解释**：
    构建任务编号。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  artifacts.daily_build_number
    string    **参数解释**：
    构建任务序号。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  artifacts.file_size
    string    **参数解释**：
    产物大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  artifacts.hash_code
    array    **参数解释**：
    产物哈希码。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  artifacts.hash_code.hash_type
    string    **参数解释**：
    哈希算法。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  artifacts.hash_code.hash_value
    string    **参数解释**：
    哈希值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  artifacts.job_id
    string    **参数解释**：
    构建任务ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  artifacts.name
    string    **参数解释**：
    产物名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  artifacts.project_id
    string    **参数解释**：
    项目ID，获取方式请参见[获取项目ID](https://support.huaweicloud.com/api-codeartsrepo/codehub_api_0014.html)。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  artifacts.upload_target
    string    **参数解释**：
    产物存放平台。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
