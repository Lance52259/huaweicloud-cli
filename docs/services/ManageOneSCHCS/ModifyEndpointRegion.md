# ModifyEndpointRegion

修改服务endpoint与region关联信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"address": "127.0.0.1","port": 9595}" -X PUT "https://{endpoint}/silvan/rest/v1.0/endpoints/ecs/regions/cn-global-1"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /silvan/rest/v1.0/endpoints/{{endpoint_id}}/regions/{{region_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --endpoint_id
    required    string    path    服务自己定义的id：比如nova、cinder等，由大小写英文字符、数字、“-”组成，长度范围1~255
  --region_id
    required    string    path    区域Id:如cn-west-xian等，由大小写英文字符、数字、“-”组成，长度范围0~50
  --address
    required    string    body    服务Endpoint地址，由大小写英文字符、数字、“-”、“.”组成，长度范围1~255
  --port
    required    integer    body    服务Endpoint端口
  --authConfig
    optional    string    body    支持的token类型标识，PKIToken：国际PKIToken、STSTokenSign：STSToken、PKITokenSMS：国密PKIToken、PKITokenSMSCompatible：国密/国际PKIToken
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ModifyEndpointRegion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyEndpointRegion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "address": "value",
    "authConfig": "value",
    "port": 1
  },
  "path": {
    "endpoint_id": "value",
    "region_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ModifyEndpointRegion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operate": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
