# ListArtifactoryStorageStatistic

查询存储容量趋势

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/{{tenant_id}}/{{project_id}}/storageinfo/statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tenant_id
    required    string    path    租户id
  --end_time
    optional    string    query    终止时间
  --instance_id
    optional    string    query    实例id
  --repo
    optional    string    query    仓库id
  --start_time
    optional    string    query    起始时间
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact ListArtifactoryStorageStatistic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact ListArtifactoryStorageStatistic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "tenant_id": "value"
  },
  "query": {
    "end_time": "value",
    "instance_id": "value",
    "repo": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact ListArtifactoryStorageStatistic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    请求成功或失败状态。
    **取值范围**：
    - success：请求成功。
    - error：请求失败。
  trace_id
    string    **参数解释**：
    请求ID，当前请求唯一标识。
    **取值范围**：
    数字及中划线（-）组成的字符串。
  result.[N].filesCount
    integer    参数解释:
    文件总数。
    取值范围:
    不涉及。
  result.[N].usedSpaceLength
    integer    参数解释:
    占用空间(字节)。
    取值范围:
    不涉及。
  result.[N].usedSpace
    string    参数解释:
    占用空间。
    取值范围:
    不涉及。
  result.[N].summaryDate
    string    参数解释:
    统计日期。
    取值范围:
    不涉及。
  result.[N].foldersCount
    integer    参数解释:
    文件夹总数。
    取值范围:
    不涉及。
  result.[N].itemsCount
    integer    参数解释:
    文件及文件夹总数。
    取值范围:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "filesCount": 0,
      "foldersCount": 0,
      "itemsCount": 0,
      "summaryDate": "string",
      "usedSpace": "string",
      "usedSpaceLength": 0
    }
  ],
  "status": "success",
  "trace_id": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "status": "string",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
