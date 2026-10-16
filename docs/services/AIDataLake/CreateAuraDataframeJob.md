# CreateAuraDataframeJob

创建Dataframe Job。
用户通过此接口在指定端点创建Dataframe Job。
此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/aura-dataframe-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --endpoint_name
    required    string    body    **参数解释**：Endpoint名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：作业名称。 
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --agency_name
    optional    string    body    **参数解释**：委托名称。 
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --config.entrypoint
    optional    string    body    **参数解释**：运行作业主脚本。 
    **约束限制**：不涉及。
    **取值范围**：长度为1~1024个字符。
    **默认取值**：不涉及。
  --config.job_config.cpu
    optional    integer    body    **参数解释**：CPU数量（单位：毫核） 
    **约束限制**：不涉及。
    **取值范围**：300~100000，包含边界值。
    **默认取值**：不涉及。
  --config.job_config.gpu
    optional    integer    body    **参数解释**：GPU配置，卡数。 
    **约束限制**：不涉及。
    **取值范围**：1~8，包含边界值。
    **默认取值**：不涉及。
  --config.job_config.memory
    optional    integer    body    **参数解释**：内存配置（单位：兆字节） 
    **约束限制**：不涉及。
    **取值范围**：500~204800，包含边界值。
    **默认取值**：不涉及。
  --config.job_config.npu
    optional    integer    body    **参数解释**：NPU配置，卡数。 
    **约束限制**：不涉及。
    **取值范围**：1~8，包含边界值。
    **默认取值**：不涉及。
  --config.runtime_env.dependency_dir.[N]
    optional    array<string>    body    **参数解释**：作业依赖的zip包路径。 
    **约束限制**：不涉及。
    **取值范围**：长度为1~1024的任意字符组合。
    **默认取值**：不涉及。
  --config.runtime_env.env_vars.{*}
    optional    string    body    **参数解释**：作业运行环境变量。 
    **约束限制**：不涉及。
    **取值范围**：长度为0~1024。
    **默认取值**：不涉及。
  --config.runtime_env.pip.[N]
    optional    array<string>    body    **参数解释**：作业运行依赖的软件包列表。 
    **约束限制**：不涉及。
    **取值范围**：长度为0~1024。
    **默认取值**：不涉及。
  --config.runtime_env.python_version
    optional    string    body    **参数解释**：作业运行Dataframe版本号。 
    **约束限制**：不涉及。
    **取值范围**：长度为1~1024的任意字符组合。
    **默认取值**：不涉及。
  --config.runtime_env.working_dir
    optional    string    body    **参数解释**：作业运行工作目录。 
    **约束限制**：不涉及。
    **取值范围**：长度为1~1024的任意字符组合。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：描述信息。
    **约束限制**：不涉及。
    **取值范围**：长度为0-1024的任意字符组合，不包含“!”、“<”、“>”、“=”、“&”、“"”、“'”。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud AIDataLake CreateAuraDataframeJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateAuraDataframeJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "config": {
      "entrypoint": "value",
      "job_config": {
        "cpu": 1,
        "gpu": 1,
        "memory": 1,
        "npu": 1
      },
      "runtime_env": {
        "dependency_dir": [
          {}
        ],
        "env_vars": {
          "{*}": "value"
        },
        "pip": [
          {}
        ],
        "python_version": "value",
        "working_dir": "value"
      }
    },
    "description": "value",
    "endpoint_name": "value",
    "name": "value"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

```bash
hcloud AIDataLake CreateAuraDataframeJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
