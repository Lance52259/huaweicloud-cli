# ListConfigurationsInstances

查询指定参数模板可被应用的实例。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/{{configuration_id}}/applicable-instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --configuration_id
    required    string    path    参数模板ID。
    
    通过调用[查询参数模板](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlConfigurations.html)接口获取。
    
    请求响应成功后在响应消息体中包含的“id”的值即为configuration_id值。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ListConfigurationsInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListConfigurationsInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "configuration_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ListConfigurationsInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "instance_id": "75e1935142974ca685357dc784626f22in07",
      "instance_name": "gauss-ff14-hll"
    },
    {
      "instance_id": "cf72c31a689c40b7883c355a0bb5cc1din07",
      "instance_name": "tst-bbbnew"
    },
    {
      "instance_id": "4a99fbae95df43648281cdd9e269c1c7in07",
      "instance_name": "gauss-62d8"
    },
    {
      "instance_id": "fb6244dc9b1443b7ad0aae81283d5d28in07",
      "instance_name": "gauss-test-1"
    },
    {
      "instance_id": "2260da7e105e485ebc9c060c1663d89ain07",
      "instance_name": "gauss-f4c6-cx"
    },
    {
      "instance_id": "1cf7357f931448f89229de664c114d05in07",
      "instance_name": "gauss-wry-0710-3"
    },
    {
      "instance_id": "5280b1a667d142378fe28816afb2e4b8in07",
      "instance_name": "taurus_WAkJSzVy"
    },
    {
      "instance_id": "56c6924923804259a1b15b846c6b4bf1in07",
      "instance_name": "tck-update3"
    },
    {
      "instance_id": "72a8f4287e04427985087795825fcddain07",
      "instance_name": "critBack"
    },
    {
      "instance_id": "c5df1dec75ed48ab85fe52c72ba784bbin07",
      "instance_name": "gauss-f873-cx"
    }
  ],
  "total_count": 10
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
