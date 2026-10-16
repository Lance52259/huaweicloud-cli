# CreateAuraSqlSession

创建SQL Session。
用户通过此接口在指定端点创建SQL Session，通过输入端点id、LakeFormation配置，返回Session信息。
此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/aura-sessions`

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
  --catalog_context.catalog_name
    required    string    body    **参数解释**：LakeFormation的catalogName。
    **约束限制**：不涉及。
    **取值范围**：长度为1~255个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --endpoint_name
    required    string    body    **参数解释**：Endpoint名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --agency_name
    optional    string    body    **参数解释**：委托名称。
    **约束限制**：具体请参见[[配置Aura委托](https://support.huaweicloud.com/usermanual-aidatalake/aidatalake_01_0078.html#section4)](tag:HEC)[[配置Aura委托](https://support.huaweicloud.com/intl/zh-cn/usermanual-aidatalake/aidatalake_01_0078.html#section4)](tag:hws_hk)。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --cpu
    optional    integer    body    **参数解释**：会话维度指定的 CN（计算节点）CPU 资源规格，单位：毫核（millicores）。
    **约束限制**：可选；不传时回退到全局配置 getCnCpuLimit；
    INNER_SESSION/维护语句场景不消费该字段，资源规格继承父会话 CN；
    上限 48000 毫核（48 核），超上限返回 400 INVALID_PARAMETER。
    **取值范围**：(0, 48000] 毫核。
    **默认取值**：不传时取全局配置兜底值（如 4000 毫核）。
  --max_retry_times
    optional    integer    body    **参数解释**：资源不足时重试次数。
    **约束限制**：不涉及。
    **取值范围**：1~2147483647。
    **默认取值**：不涉及。
  --memory
    optional    integer    body    **参数解释**：会话维度指定的 CN（计算节点）Memory 资源规格，单位：MB。
    **约束限制**：可选；不传时回退到全局配置 getCnMemoryLimit；
    INNER_SESSION/维护语句场景不消费该字段，资源规格继承父会话 CN；
    上限 393216 MB（384 GB），超上限返回 400 INVALID_PARAMETER。
    **取值范围**：(0, 393216] MB。
    **默认取值**：不传时取全局配置兜底值（如 16384 MB）。
  --priority
    optional    integer    body    **参数解释**：优先级（1~9，9为最高优先级）。
    **约束限制**：不涉及。
    **取值范围**：1~9。
    **默认取值**：5。
  --wait_timeout
    optional    integer    body    **参数解释**：创建session排队等待时间，单位：秒。
    **约束限制**：不涉及。
    **取值范围**：300~86400。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud AIDataLake CreateAuraSqlSession --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateAuraSqlSession --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "catalog_context": {
      "catalog_name": "value"
    },
    "cpu": 1,
    "endpoint_name": "value",
    "max_retry_times": 1,
    "memory": 1,
    "priority": 1,
    "wait_timeout": 1
  },
  "path": {
    "workspace_id": "value"
  }
}
```

```bash
hcloud AIDataLake CreateAuraSqlSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
