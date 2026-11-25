# ListRecycleInstances

查询回收站实例信息

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/recycle-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --limit
    optional    integer    query    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

```bash
hcloud GaussDB ListRecycleInstances --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "backup_level": "2",
      "create_at": 1712656933705,
      "data_vip": "172.16.1.234",
      "data_vip_ipv6": null,
      "deleted_at": 1712659228276,
      "engine_name": "taurus",
      "engine_version": "2.0.51.240300",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "ha_mode": "StandSingle",
      "id": "090e539b45e047ee9cc17750b321ef7ein07",
      "name": "gauss-dd-single",
      "pay_model": "0",
      "recycle_backup_id": "c62e218ccd6c49098baa925453c65e29br07",
      "recycle_backups": [
        {
          "backup_id": "c62e218ccd6c49098baa925453c65e29br07",
          "backup_level": "2",
          "backup_name": "taurus-090e539b45e047ee9cc17750b321ef7ein07-2024112609134619",
          "begin_time": 1764148420050,
          "end_time": 1764148668780,
          "size": 74678272,
          "status": "Active"
        },
        {
          "backup_id": "97ae2184446c49098baa925453c65e29br07",
          "backup_level": "2",
          "backup_name": "taurus-090e539b45e047ee9cc17750b321ef7ein07-2025112609134619",
          "begin_time": 1764148426056,
          "end_time": 1764148668780,
          "size": 75678272,
          "status": "Active"
        }
      ],
      "recycle_status": "Active",
      "retention_days": 7
    },
    {
      "backup_level": "2",
      "create_at": 1712658210524,
      "data_vip": "172.16.1.194",
      "data_vip_ipv6": null,
      "deleted_at": 1712659158927,
      "engine_name": "taurus",
      "engine_version": "2.0.51.240300",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "ha_mode": "StandSingle",
      "id": "632423cc56c348bd967b3a03e7abdab9in07",
      "name": "gauss-dd-single",
      "pay_model": "0",
      "recycle_backup_id": "70d03dc459304f7298c0f5b49286f37cbr07",
      "recycle_backups": [
        {
          "backup_id": "70d03dc459304f7298c0f5b49286f37cbr07",
          "backup_level": "2",
          "backup_name": "taurus-632423cc56c348bd967b3a03e7abdab9in07-2024112609134619",
          "begin_time": 1764148420050,
          "end_time": 1764148668780,
          "size": 74678272,
          "status": "Active"
        }
      ],
      "recycle_status": "Active",
      "retention_days": -1
    }
  ],
  "total_count": 2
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
