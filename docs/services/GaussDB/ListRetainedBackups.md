# ListRetainedBackups

查询实例释放后保留在回收站中的备份列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/recycle-backups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文。
    - zh-cn：中文。
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    通过调用[查询回收站实例信息](https://support.huaweicloud.com/api-taurusdb/ListRecycleInstances.html)接口获取。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    
    查询记录数。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    1-100。
    
    **默认取值**：
    
    100。
  --offset
    optional    integer    query    **参数解释**：
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    ≥0。
    
    **默认取值**：
    
    0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ListRetainedBackups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListRetainedBackups --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ListRetainedBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy
    string    **参数解释**：
    
    保留策略信息。
  policy.backup_retention_strategy
    string    **参数解释**：
    
    实例释放保留策略。
    
    **约束限制**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  recycle_backup_infos
    array    **参数解释**：
    
    保留备份信息列表。
  recycle_backup_infos.backup_id
    string    **参数解释**：
    
    备份ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  recycle_backup_infos.backup_level
    string    **参数解释**：
    
    备份级别，即备份位置。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - 1：一级备份。
    - 2：二级备份。
    
    **默认取值**：
    
    不涉及。
  recycle_backup_infos.backup_name
    string    **参数解释**：
    
    备份名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  recycle_backup_infos.backup_type
    string    **参数解释**：
    
    备份类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - auto：自动全量备份。
    - manual：手动全量备份。
    - differential：差量备份。
    - sparse：稀疏备份。
    - recycle: 回收站备份。
    
    **默认取值**：
    
    不涉及。
  recycle_backup_infos.begin_time
    string    **参数解释**：
    
    备份开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  recycle_backup_infos.end_time
    string    **参数解释**：
    
    备份结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”，且大于备份开始时间。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  recycle_backup_infos.instance_id
    string    **参数解释**：
    
    源实例ID（已释放实例）。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  recycle_backup_infos.size
    integer    **参数解释**：
    
    备份大小，单位MB。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  recycle_backup_infos.status
    string    **参数解释**：
    
    备份状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    Active：可用。
    
    **默认取值**：
    
    不涉及。
  total
    integer    **参数解释**：
    
    保留备份总数。
    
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
  "policy": {
    "backup_retention_strategy": "retain_all"
  },
  "recycle_backup_infos": [
    {
      "backup_id": "43e64a863b8647b89a8becd1e80d2a87br07",
      "backup_level": "2",
      "backup_name": "backup-test",
      "backup_type": "manual",
      "begin_time": "2026-07-30T08:30:00Z",
      "end_time": "2026-07-30T08:35:00Z",
      "instance_id": "61a4ea66210545909d74a05c27a7179ein07",
      "size": 3218,
      "status": "Active"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
