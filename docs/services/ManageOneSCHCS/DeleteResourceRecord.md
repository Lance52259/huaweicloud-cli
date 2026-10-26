# DeleteResourceRecord

删除资源及对应的记录。

curl调用示例:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXX" -H 'Content-Type:application/json;charset=utf8' -X DELETE -d'{json}'  https://accessip:port/rest/resource-lifecycle/v3.0/records/resource/{resource_id}
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/resource-lifecycle/v3.0/records/resource/{{resource_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --resource_id
    required    string    path    资源ID，最大长度64。
  --cloud_infra_id
    optional    string    body    云资源池ID，1~64位。
  --region_id
    optional    string    body    区域ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS DeleteResourceRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS DeleteResourceRecord --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "region_id": "value"
  },
  "path": {
    "resource_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS DeleteResourceRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
