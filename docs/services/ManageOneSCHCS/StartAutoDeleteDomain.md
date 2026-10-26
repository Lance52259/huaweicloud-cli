# StartAutoDeleteDomain

启动自动删除租户任务。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X DELETE "https://ip:port/rest/vdc/v3.0/domains/{domain_id}?scene=pwdVerify&proof=123"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/vdc/v3.0/domains/{{domain_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户 ID
  --proof
    optional    string    query    二次校验码
  --scene
    optional    string    query    校验场景，如pwdVerify
  --type
    optional    string    query    租户类型，AGENCY:代维租户，删除代维租户时必填。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS StartAutoDeleteDomain --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS StartAutoDeleteDomain --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "proof": "value",
    "scene": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS StartAutoDeleteDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
