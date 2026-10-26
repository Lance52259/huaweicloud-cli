# DeleteSnapshotGroup

删除快照一致性组。标准快照当前只在部分区域支持，具体的区域列表请通过控制台查询。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`DELETE /v5/{{project_id}}/snapshot-groups/{{snapshot_group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_group_id
    required    string    path    **参数解释**
    快照一致性组ID。
    可通过[查询快照一致性组列表](ListSnapshotGroup.xml)接口获取快照一致性组ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
```

## 请求示例

```bash
hcloud EVS DeleteSnapshotGroup --cli-profile=profileName --project_id=value --snapshot_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释**
    任务ID。
    如果需要查询job的状态，请参考：["[查询job的状态](https://support.huaweicloud.com/api-evs/evs_04_0054.html)"](tag:hws)["[查询job的状态](https://support.huaweicloud.com/intl/zh-cn/api-evs/evs_04_0054.html)"](tag:hws_hk)。
     **取值范围**
     不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "EVS.XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
