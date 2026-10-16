# ListMigrationRecord

查询资源迁移记录

- 云服务：EPS（EPS）
- 接口版本：v1
- 请求方式：`GET /v1.0/enterprise-projects/migrate-record/list`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_time
    optional    string    query    结束时间
  --limit
    optional    integer    query    查询记录数
  --offset
    optional    string    query    索引位置，从offset指定的下一条数据开始查询
  --resource_id
    optional    string    query    资源ID
  --start_time
    optional    string    query    开始时间
```

## 请求示例

1. 执行 `hcloud EPS ListMigrationRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EPS ListMigrationRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": "value",
    "resource_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud EPS ListMigrationRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records.[N].associated
    boolean    是否关联迁移
  records.[N].code
    string    响应码
  records.[N].message
    string    响应信息
  records.[N].project_id
    string    项目ID
  records.[N].project_name
    string    项目名称
  records.[N].region_id
    string    区域ID
  records.[N].event_time
    string    事件时间
  records.[N].user_name
    string    用户名
  records.[N].operate_type
    string    迁移类型
  records.[N].resource_id
    string    资源ID
  records.[N].resource_name
    string    资源名称
  records.[N].resource_type
    string    资源类型
  records.[N].initiate_ep_id
    string    发起迁移的企业项目ID
  records.[N].initiate_ep_name
    string    发起迁移的业项目名称
  records.[N].origin_ep_id
    string    源企业项目ID
  records.[N].origin_ep_name
    string    源企业项目名称
  records.[N].target_ep_id
    string    目标企业项目ID
  records.[N].target_ep_name
    string    目标企业项目名称
  records.[N].exist_failed
    string    是否存在失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "associated": "false",
      "code": "0",
      "event_time": 1753267100170,
      "exist_failed\"": false,
      "initiate_ep_id\"": "0",
      "initiate_ep_name": "default",
      "message": "success",
      "operate_type": "migrateOut",
      "origin_ep_id": "0",
      "origin_ep_name": "default",
      "project_id": "05c734153980d4202f2ec0176f1ef6b9",
      "project_name": "cn-north-7",
      "region_id": "cn-north-7",
      "resource_id": "295f88ce-7036-4eb0-b51e-9a8111933acd",
      "resource_name": "cceccc-cce-node-tcumn",
      "resource_type": "security-groups",
      "target_ep_id": "fb26433d-734b-4909-bcdb-45157785fb26",
      "target_ep_name": "dwq",
      "user_name": "xxx"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
