# CreateSnapshotGroup

创建快照一致性组。标准快照当前只在部分区域支持，具体的区域列表请通过控制台查询。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/snapshot-groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_group.description
    optional    string    body    **参数解释**
    快照一致性组描述。
    **约束限制**
    最大支持255个字节。
    **取值范围**
    最小长度：0
    最大长度：255
    **默认取值**
    不涉及。
  --snapshot_group.enterprise_project_id
    optional    string    body    **参数解释**
    快照一致性组所属的企业项目ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --snapshot_group.incremental
    optional    boolean    body    **参数解释**
    是否创建增量快照。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --snapshot_group.instant_access
    optional    boolean    body    **参数解释**
    是否开启快照极速可用。
    **约束限制**
    不涉及。
    **取值范围**
    - true：开启。
    - false：关闭。
    **默认取值**
    false
  --snapshot_group.name
    optional    string    body    **参数解释**
    快照一致性组名称。
    **约束限制**
    最大支持255个字节。
    **取值范围**
    最小长度：0
    最大长度：255
    **默认取值**
    不涉及。
  --snapshot_group.server_id
    optional    string    body    **参数解释**
    云服务器id。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --snapshot_group.tags.{*}
    optional    string    body    **参数解释**
    快照一致性组的标签。
    标签的value：String类型，最大长度43个字符，可以为空字符串。
    由英文字母、数字、下划线、点、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
    
    标签的value：String类型，最大长度43个字符，可以为空字符串。
    由英文字母、数字、下划线、点、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --snapshot_group.volume_ids.[N]
    optional    array<string>    body    **参数解释**
    云硬盘id列表。
    **约束限制**
    格式为ids=["id1","id2",...,"idx"]。
    如果设置了server_id，则该参数只能设置指定实例内已挂载的云硬盘，不再支持设置多个跨实例的云硬盘ID。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EVS CreateSnapshotGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CreateSnapshotGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "snapshot_group": {
      "description": "string",
      "enterprise_project_id": "string",
      "incremental": true,
      "instant_access": true,
      "name": "string",
      "server_id": "string",
      "tags": {
        "{*}": "value"
      },
      "volume_ids": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EVS CreateSnapshotGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释**
    任务ID。
     - 如果需要查询job的状态，请参考：["[查询job的状态](https://support.huaweicloud.com/api-evs/evs_04_0054.html)"](tag:hws)["[查询job的状态](https://support.huaweicloud.com/intl/zh-cn/api-evs/evs_04_0054.html)"](tag:hws_hk)。
    **取值范围**
    不涉及。
  snapshot_group_id
    string    **参数解释**
    快照一致性组ID。
    **取值范围**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "XXXXX",
  "snapshot_group_id": "XXXXXX"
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
