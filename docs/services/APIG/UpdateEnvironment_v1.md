# UpdateEnvironment

修改指定环境的信息。其中可修改的属性为：name、remark，其它属性不可修改。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`PUT /v1.0/apigw/envs/{{env_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --env_id
    required    string    path    环境的ID，可通过查询环境信息获取该ID
  --name
    required    string    body    环境的名称，支持英文，数字，下划线，且只能以英文字母开头，3 ~ 64字符。
  --remark
    optional    string    body    描述信息，字符长度不能大于255
    > 中文字符必须为UTF-8或者unicode编码。
```

## 请求示例

```bash
hcloud APIG UpdateEnvironment/v1 --cli-profile=profileName --env_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    string    创建时间
  name
    string    环境名称
  remark
    string    描述信息
  id
    string    环境id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2017-12-28T12:50:47.0744311Z",
  "id": "cca3616a-f368-4b32-9064-b2a631cb3eeb",
  "name": "DEV",
  "remark": "开发环境"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
