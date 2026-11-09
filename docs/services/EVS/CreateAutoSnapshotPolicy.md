# CreateAutoSnapshotPolicy

创建自动快照策略。标准快照当前只在部分区域支持，具体的区域列表请通过控制台查询。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/snapshot-policies`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_policy.name
    required    string    body    自动快照策略名称。最大支持255个字节。
    
    最小长度：0
    
    最大长度：255
  --snapshot_policy.retention_days
    required    integer    body    设置快照的保留时间，单位为天。保留时间到期后快照会被自动释放，取值范围：1~65536。 缺省值：-1，表示快照持续保留。
  --snapshot_policy.time_points.[N]
    required    array<string>    body    自动快照的创建时间点。使用 UTC +8 时间，单位为小时。取值范围为 0~23，代表 00:00 至 23:00 共 24 个时间点，如 1 表示 01:00。
    
    当一天内需要创建多次自动快照时，可以传入多个时间点：
    
    最多传入 24 个时间点。
    多个时间点用一个格式类似"0", "1", … "23"的 JSON 数组表示，时间点之间用半角逗号（,）隔开。
  --snapshot_policy.enterprise_project_id
    optional    string    body    企业项目id。
  --snapshot_policy.repeat_interval_days
    optional    integer    body    自动快照的间隔日期，单位为天，取值范围为 1~30,如1表示每天。
  --snapshot_policy.repeat_weekdays.[N]
    optional    array<string>    body    自动快照的重复日期，单位为天，周期为星期。取值范围为 1~7，如 1 表示周一。
    
    当一星期内需要创建多次自动快照时，可以传入多个时间点：
    
    最多传入 7 个时间点。
    多个时间点用一个格式类似"1", "2", … "7"的 JSON 数组表示，时间点之间用半角逗号（,）隔开。
  --snapshot_policy.tags.{*}
    optional    string    body    设置自动快照策略的标签。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EVS CreateAutoSnapshotPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CreateAutoSnapshotPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "snapshot_policy": {
      "enterprise_project_id": "string",
      "name": "string",
      "repeat_interval_days": 0,
      "repeat_weekdays": [
        {}
      ],
      "retention_days": 0,
      "tags": {
        "{*}": "value"
      },
      "time_points": [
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
hcloud EVS CreateAutoSnapshotPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snapshot_policy.id
    string    自动快照策略ID。
  snapshot_policy.name
    string    自动快照策略名称。最大支持255个字节。
    
    最小长度：0
    
    最大长度：255
  snapshot_policy.repeat_weekdays.[N]
    array<string>    自动快照的重复日期，单位为天，周期为星期。取值范围为 1~7，如 1 表示周一。
    
    当一星期内需要创建多次自动快照时，可以传入多个时间点：
    
    最多传入 7 个时间点。
    多个时间点用一个格式类似"1", "2", … "7"的 JSON 数组表示，时间点之间用半角逗号（,）隔开。
  snapshot_policy.repeat_interval_days
    integer    自动快照的间隔日期，单位为天，取值范围为 1~30,如1表示每天。
  snapshot_policy.time_points.[N]
    array<string>    自动快照的创建时间点。使用 UTC +8 时间，单位为小时。取值范围为 0~23，代表 00:00 至 23:00 共 24 个时间点，如 1 表示 01:00。
    
    当一天内需要创建多次自动快照时，可以传入多个时间点：
    
    最多传入 24 个时间点。
    多个时间点用一个格式类似"0", "1", … "23"的 JSON 数组表示，时间点之间用半角逗号（,）隔开。
  snapshot_policy.retention_days
    integer    设置快照的保留时间，单位为天。保留时间到期后快照会被自动释放，取值范围：1~65536。 缺省值：-1，表示快照持续保留。
  snapshot_policy.created_at
    string    自动快照策略的创建时间。
  snapshot_policy.updated_at
    string    自动快照策略的更新时间。
  snapshot_policy.tags.{*}
    string    设置自动快照策略的标签。
  snapshot_policy.enterprise_project_id
    string    企业项目id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "snapshot_policy": {
    "created_at": "string",
    "enterprise_project_id": "string",
    "id": "string",
    "name": "string",
    "repeat_interval_days": 0,
    "repeat_weekdays": [
      "string"
    ],
    "retention_days": 0,
    "tags": {
      "{*}": "string"
    },
    "time_points": [
      "string"
    ],
    "updated_at": "string"
  }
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
