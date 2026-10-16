# ListAutoLaunchGroups

获取租户创建的所有的智能购买组

- 云服务：CMS（CMS）
- 接口版本：v1
- 请求方式：`GET /v2/{{domain_id}}/auto-launch-groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户域ID
  --limit
    optional    integer    query    查询返回智能购买组的数量限制
    取值范围：1-1000。
  --marker
    optional    string    query    取值为上一页数据的最后一条记录的唯一标识
  --name
    optional    string    query    智能购买组名称
  --valid_since
    optional    string    query    请求开始时间，按照时间范围过滤
    按照ISO8601标准表示，并使用UTC +0时间，格式为yyyy-MM-ddTHH:mm:ssZ
  --valid_until
    optional    string    query    请求结束时间,按照时间范围过滤
    按照ISO8601标准表示，并使用UTC +0时间，格式为yyyy-MM-ddTHH:mm:ssZ
```

## 请求示例

1. 执行 `hcloud CMS ListAutoLaunchGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CMS ListAutoLaunchGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "name": "value",
    "valid_since": "value",
    "valid_until": "value"
  }
}
```

```bash
hcloud CMS ListAutoLaunchGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  auto_launch_groups.[N].id
    string    智能购买组ID
  auto_launch_groups.[N].name
    string    智能购买组的名称
  auto_launch_groups.[N].type
    string    请求类型
  auto_launch_groups.[N].status
    string    智能购买组的运行状态，枚举值
    SUBMITTED：已提交
    ACTIVE：运行中
    DELETING：删除中
    DELETED：已删除
  auto_launch_groups.[N].task_state
    string    智能购买组的任务状态，枚举值
    HANDLING：购买中
    FULFILLED：智能购买组已满配
    ERROR：智能购买组异常
  auto_launch_groups.[N].valid_since
    string    开始时间
  auto_launch_groups.[N].valid_until
    string    结束时间
  page_info.next_marker
    string    返回下一页查询地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auto_launch_groups": [
    {
      "id": "616fb98f-46ca-475e-917e-2563e5a8cd19",
      "name": "autoLaunchGroup1",
      "status": "ACTIVE",
      "task_state": "FULFILLED",
      "type": "maintain",
      "valid_since": "2022-11-04T15:58:13Z",
      "valid_until": "2022-11-06T15:58:13Z"
    }
  ],
  "page_info": {
    "next_marker": "616fb98f-46ca-475e-917e-2563e5a8cd19"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
