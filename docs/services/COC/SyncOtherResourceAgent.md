# SyncOtherResourceAgent

同步线下IDC资源Agent信息。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/other-resources/uniagent/sync`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_infos.[N].id
    optional    string    body    **参数解释：**
    资源在coc-cmdb存储的id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --resource_infos.[N].region_id
    optional    string    body    **参数解释：**
    资源所属的region id。
    **约束限制：**
    不涉及。
    **取值范围：**
    资源对应区域id。
    **默认取值：**
    不涉及。
  --resource_infos.[N].resource_id
    optional    string    body    **参数解释：**
    资源id。
    **约束限制：**
    不涉及。
    **取值范围：**
    用户选择的资源对应的资源id。
    **默认取值：**
    不涉及。
  --vendor
    optional    string    body    **参数解释：**
    云厂商。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 华为云资源同步时，可以不传。
    - 阿里云资源同步时，传ALI。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC SyncOtherResourceAgent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC SyncOtherResourceAgent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "resource_infos": [
      {
        "id": "value",
        "region_id": "value",
        "resource_id": "value"
      }
    ],
    "vendor": "value"
  }
}
```

```bash
hcloud COC SyncOtherResourceAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    任务id。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "ed0e78ed-91ee-4ef1-ad9f-39daea9cd352"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
