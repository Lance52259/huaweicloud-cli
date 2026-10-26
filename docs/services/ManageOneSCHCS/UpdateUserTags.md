# UpdateUserTags

修改用户标签。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X POST -d "{json}" "https://{endpoint}/rest/vdc/v3.0/users/{user_id}/tags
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
- 请求方式：`POST /rest/vdc/v3.0/users/{{user_id}}/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --user_id
    required    string    path    用户 ID，长度：1到36个字符。
  --add_tags.[N].key
    optional    string    body    标签key。
  --add_tags.[N].value
    optional    string    body    标签value。
  --delete_tags.[N].key
    optional    string    body    标签key。
  --delete_tags.[N].value
    optional    string    body    标签value。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateUserTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateUserTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "add_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "delete_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "user_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateUserTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
