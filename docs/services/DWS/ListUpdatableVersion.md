# ListUpdatableVersion

获取集群可升级的目标版本。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/upgrade-management/avail-versions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    10
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
  --type
    optional    string    query    **参数解释**：
    升级类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    cluster：集群升级。
    hotpatch：热补丁升级。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWS ListUpdatableVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListUpdatableVersion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWS ListUpdatableVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    集群升级路径总条数。
    **取值范围**：
    不涉及。
  items.[N].id
    string    **参数解释**：
    升级项ID。
    **取值范围**：
    不涉及。
  items.[N].from
    string    **参数解释**：
    起始版本。
    **取值范围**：
    不涉及。
  items.[N].to
    string    **参数解释**：
    目标版本。
    **取值范围**：
    不涉及。
  items.[N].status
    string    **参数解释**：
    升级路径状态。
    **取值范围**：
    - Waiting：待升级。
    - Update_Running：升级中。
    - Update_Success：升级成功。
    - Update_Failure：升级失败。
    - Rollback_Running：回滚中。
    - Rollback_Failure：回滚失败。
    - Commit_Running：提交中。
    - Commit_Failure：提交失败。
    - Completed：升级完成。
    - Disable：不支持升级。
    - Install_Running：热补丁安装中。
    - Uninstall_Failure：热补丁卸载重。
    - Commit_HotPatch_Failure：热补丁提交失败。
  items.[N].process
    string    **参数解释**：
    升级进度。
    **取值范围**：
    不涉及。
  items.[N].start_time
    string    **参数解释**：
    起始时间。
    **取值范围**：
    不涉及。
  items.[N].end_time
    string    **参数解释**：
    结束时间。
    **取值范围**：
    不涉及。
  items.[N].job_id
    string    **参数解释**：
    升级任务ID。
    **取值范围**：
    不涉及。
  items.[N].failed_reason
    string    **参数解释**：
    失败原因。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "end_time": "",
      "failed_reason": null,
      "from": "8.2.0",
      "id": "930d2820-fc17-4a42-9a50-eb695bf05e83",
      "job_id": "2c90804789bf441e0189bf4c78fd0001",
      "process": "0",
      "start_time": "2023-08-04T06:54:52",
      "status": "Update_Success",
      "to": "8.2.0.100"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
