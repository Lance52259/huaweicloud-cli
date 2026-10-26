# ListStreamForbidden

查询禁播黑名单列表

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/stream/blocks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain
    required    string    query    推流域名
  --app_name
    optional    string    query    应用名称，不指定则查询domain下所有应用的禁止直播推流信息
  --page
    optional    integer    query    分页编号。
    默认为0。
  --size
    optional    integer    query    每页记录数。
    
    取值范围：1-100。
    
    默认为10。
  --stream_name
    optional    string    query    流名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live ListStreamForbidden/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListStreamForbidden/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "domain": "value",
    "page": 1,
    "size": 1,
    "stream_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live ListStreamForbidden/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询结果的总元素数量
  blocks.[N].app_name
    string    流应用名称
  blocks.[N].stream_name
    string    流名称
  blocks.[N].resume_time
    string    恢复流时间，格式：yyyy-mm-ddThh:mm:ssZ，UTC时间，不指定则默认7天，最大禁推为90天
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "blocks": [
    {
      "app_name": "live",
      "resume_time": "2018-05-19T21:10:15Z",
      "stream_name": "test_001"
    },
    {
      "app_name": "live",
      "resume_time": "2018-06-12T20:10:10Z",
      "stream_name": "test_002"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "分页编号必须大于0。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
