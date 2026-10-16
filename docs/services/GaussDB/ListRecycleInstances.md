# ListRecycleInstances

查询回收站实例信息

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/recycle-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    数据总数
  instances.[N].id
    string    实例ID。
  instances.[N].name
    string    实例名称。
  instances.[N].ha_mode
    string    实例类型。
  instances.[N].engine_name
    string    引擎名称。
  instances.[N].engine_version
    string    引擎版本。
  instances.[N].pay_model
    string    计费模式。
  instances.[N].create_at
    integer    创建时间。
  instances.[N].deleted_at
    integer    删除时间。
  instances.[N].volume_type
    string    磁盘类型。
  instances.[N].volume_size
    string    磁盘大小。
  instances.[N].data_vip
    string    数据面VIP。
  instances.[N].data_vip_ipv6
    string    数据面IPV6。
  instances.[N].enterprise_project_id
    string    企业项目ID。
  instances.[N].enterprise_project_name
    string    企业项目名称。
  instances.[N].backup_level
    string    备份级别。
  instances.[N].recycle_backup_id
    string    备份ID。
  instances.[N].recycle_status
    string    回收状态。
  instances.[N].recycle_backups.[N].backup_level
    string    备份级别。
  instances.[N].recycle_backups.[N].backup_id
    string    备份ID。
  instances.[N].recycle_backups.[N].backup_name
    string    备份名称。
  instances.[N].recycle_backups.[N].size
    integer    备份大小，单位是字节。
  instances.[N].recycle_backups.[N].status
    string    回收状态。
  instances.[N].recycle_backups.[N].begin_time
    integer    备份开始时间。
  instances.[N].recycle_backups.[N].end_time
    integer    备份结束时间。
```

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
          "backup_level": 2,
          "backup_name": "taurus-090e539b45e047ee9cc17750b321ef7ein07-2024112609134619",
          "begin_time": 1764148420050,
          "end_time": 1764148668780,
          "size": 74678272,
          "status": "Active"
        },
        {
          "backup_id": "97ae2184446c49098baa925453c65e29br07",
          "backup_level": 2,
          "backup_name": "taurus-090e539b45e047ee9cc17750b321ef7ein07-2025112609134619",
          "begin_time": 1764148426056,
          "end_time": 1764148668780,
          "size": 75678272,
          "status": "Active"
        }
      ],
      "recycle_status": "Active",
      "volume_size": "0",
      "volume_type": ""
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
          "backup_level": 2,
          "backup_name": "taurus-632423cc56c348bd967b3a03e7abdab9in07-2024112609134619",
          "begin_time": 1764148420050,
          "end_time": 1764148668780,
          "size": 74678272,
          "status": "Active"
        }
      ],
      "recycle_status": "Active",
      "volume_size": "0",
      "volume_type": ""
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
