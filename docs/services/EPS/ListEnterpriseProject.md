# ListEnterpriseProject

查询当前用户已授权的企业项目列表，用户可以使用企业项目绑定资源。

- 云服务：EPS（EPS）
- 接口版本：v1
- 请求方式：`GET /v1.0/enterprise-projects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    optional    string    query    企业项目ID，0表示默认企业项目
  --limit
    optional    integer    query    查询记录数默认为1000，limit最多为1000, 最小值为1
  --name
    optional    string    query    企业项目名称，支持模糊搜索
  --offset
    optional    integer    query    索引位置，从offset指定的下一条数据开始查询，必须为数字，不能为负数，默认为0
  --sort_dir
    optional    string    query    降序或升序,默认为“desc”
    。desc表示降序
    。asc 表示升序
  --sort_key
    optional    string    query    返回结果按该关键字排序（支持updated_at等关键字，默认为“created_at”）
  --status
    optional    integer    query    企业项目状态。
    1--启用，2--停用
  --type
    optional    string    query    查询项目类型。
    - prod-商用项目
    - poc-测试项目
```

## 请求示例

1. 执行 `hcloud EPS ListEnterpriseProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EPS ListEnterpriseProject --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": 1,
    "type": "value"
  }
}
```

```bash
hcloud EPS ListEnterpriseProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enterprise_projects.[N].id
    string    企业项目ID
  enterprise_projects.[N].name
    string    企业项目名称
  enterprise_projects.[N].description
    string    企业项目描述
  enterprise_projects.[N].status
    integer    企业项目状态。1启用，2停用
  enterprise_projects.[N].created_at
    string    创建时间，格式为UTC格式。如：2018-05-18T06:49:06Z。
  enterprise_projects.[N].updated_at
    string    修改时间，格式为UTC格式。如：2018-05-28T02:21:36Z。
  enterprise_projects.[N].type
    string    项目类型：
    - prod：商用项目
    - poc：测试项目
  enterprise_projects.[N].delete_flag
    boolean    删除标识，false-未删除；true-已删除
  total_count
    integer    企业项目总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enterprise_projects": [
    {
      "created_at": "2018-05-18T06:49:06Z",
      "delete_flag": false,
      "description": "hello world!",
      "id": "6fbcf2f3-3164-4d32-9a3e-a8886dc38c24",
      "name": "auto_test",
      "status": 1,
      "type": "prod",
      "updated_at": "2018-05-28T02:21:36Z"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
