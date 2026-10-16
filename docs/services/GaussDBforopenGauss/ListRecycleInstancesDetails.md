# ListRecycleInstancesDetails

查询回收站所有引擎实例列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/recycle-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --instance_name
    optional    string    query    实例名称。
  --limit
    optional    integer    query    查询记录数。默认为50，不能为负数，最小值为1，最大值为50。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListRecycleInstancesDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListRecycleInstancesDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListRecycleInstancesDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    回收站所有引擎实例总数。
  instances.[N].id
    string    实例ID。
  instances.[N].name
    string    实例名称。
  instances.[N].ha_mode
    string    部署形态(Ha:主备版;Independent:独立部署;Combined:混合部署)。
  instances.[N].engine_name
    string    引擎名称
  instances.[N].engine_version
    string    引擎版本号。
  instances.[N].pay_model
    string    计费模式（0：按需计费；1：包年/包月）。
  instances.[N].created_at
    string    创建时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  instances.[N].deleted_at
    string    删除时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  instances.[N].volume_type
    string    磁盘类型。（SAS：high；SSD：ultrahigh；ESSD：essd）。
  instances.[N].volume_size
    string    磁盘大小
  instances.[N].data_vip
    string    数据vip。
  instances.[N].enterprise_project_id
    string    企业项目ID。
  instances.[N].enterprise_project_name
    string    企业项目名称
  instances.[N].backup_level
    string    备份级别
  instances.[N].recycle_backup_id
    string    备份ID。（指删除实例时产生备份信息中的备份ID）。
  instances.[N].recycle_status
    string    回收站备份状态。（Running：运行中；Active：有效的）。
  instances.[N].mode
    string    产品类型（basic：基础版；standard：标准版；enterprise：企业版）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "backup_level": null,
      "created_at": "2022-08-09T09:26:44.000+08:00",
      "data_vip": "25.213.0.41 / 25.213.0.188 / 25.213.0.101 / 25.213.0.82",
      "deleted_at": "2022-08-09T09:26:44.000+08:00",
      "engine_name": "gaussdbv5",
      "engine_version": "V2.0-2.3.0",
      "enterprise_project_id": 0,
      "enterprise_project_name": null,
      "ha_mode": "Ha",
      "id": "21f20e55999947a9938ad0453b757e72in14",
      "mode": "enterprise",
      "name": "gaussdbv5_CCv20_bms_default_1_20220827012852",
      "pay_model": 0,
      "recycle_backup_id": "00b755ed678e41d18c74b28e2ad41bdcbr14",
      "recycle_status": "Active",
      "volume_size": "",
      "volume_type": "localssd"
    },
    {
      "backup_level": null,
      "created_at": "2022-08-09T09:26:44.000+08:00",
      "data_vip": "173.202.10.246 / 173.202.10.205 / 173.202.10.175",
      "deleted_at": "2022-08-09T09:26:44.000+08:00",
      "engine_name": "gaussdbv5",
      "engine_version": "V2.0-2.3.0",
      "enterprise_project_id": 0,
      "enterprise_project_name": null,
      "ha_mode": "Ha",
      "id": "a9df5b52b32e4571b1b6425a78a32956in14",
      "mode": "enterprise",
      "name": "ecs-lxy-backup-3",
      "pay_model": 0,
      "recycle_backup_id": "ef393704ef0045d1b6226b6f2cdc48a7br14",
      "recycle_status": "Active",
      "volume_size": "",
      "volume_type": "ultrahigh"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
