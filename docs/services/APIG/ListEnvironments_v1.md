# ListEnvironments

查询符合条件的环境列表。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/envs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --name
    optional    string    query    环境名称
  --offset
    optional    integer    query    页码，默认值：1
```

## 请求示例

```bash
hcloud APIG ListEnvironments/v1 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    符合条件的环境总数
  size
    integer    本次返回的列表长度
  envs.[N].create_time
    string    创建时间
  envs.[N].name
    string    环境名称
  envs.[N].remark
    string    描述信息
  envs.[N].id
    string    环境id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "envs": [
    {
      "create_time": "2017-12-29T03:39:03.165657Z",
      "id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "name": "RELEASE",
      "remark": "生产环境"
    },
    {
      "create_time": "2017-12-28T12:50:47Z",
      "id": "cca3616a-f368-4b32-9064-b2a631cb3eeb",
      "name": "DEVELOP",
      "remark": "开发环境"
    }
  ],
  "size": 2,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
