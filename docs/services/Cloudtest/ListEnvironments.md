# ListEnvironments

获取环境参数分组列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{project_id}}/environments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示的条目数量,最大支持200条
  --offset
    required    integer    query    起始偏移量，表示从此偏移量开始查询， offset大于等于0
```

## 请求示例

```bash
hcloud Cloudtest ListEnvironments --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  environments.[N].environment_id
    string    环境分组id
  environments.[N].environment_name
    string    环境分组名
  environments.[N].environment_description
    string    环境分组描述
  environments.[N].is_default
    boolean    是否是默认环境
  offset
    integer    偏移量，表示从此偏移量开始查询，offset大于等于0
  limit
    integer    每页显示的条目数量,最大支持200条
  total_count
    integer    环境分组总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "environments": [
    {
      "environment_description": "默认环境",
      "environment_id": "ff4893796ee1a8aa009ff3a470de55d8",
      "environment_name": "默认环境",
      "is_default": true
    }
  ],
  "limit": 1,
  "offset": 0,
  "total_count": 50
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APITEST.00XXXXXXXX",
  "error_msg": "返回的错误信息"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
