# ModifyLinks

修改服务连接信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"key": "message_list","text": "消息列表", "iconName": "message","href": "https://{endpoint}","type": "message_center","domainType": "TSI" }" -X PUT "https://{endpoint}/silvan/rest/v1.0/links/{seqId}"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /silvan/rest/v1.0/links/{{seq_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    指定语言，默认为zh-cn，因seqId唯一，可以不指定该header
  --seq_id
    required    integer    path    链接序列id唯一标识一个连接
  --href
    required    string    body    链接地址，合法的url或域名
  --key
    required    string    body    链接关键字，由不包含“<”、“>”的字符组成，长度范围1~50
  --text
    required    string    body    链接内容，由不包含“<”、“>”的字符组成，长度范围1~255
  --type
    required    string    body    链接类型，由不包含“<”、“>”的字符组成，长度范围1~50
  --domainType
    optional    string    body    OB标识，由不包含“<”、“>”的字符组成，长度范围0~100
  --iconName
    optional    string    body    链接按钮名称，由不包含“<”、“>”的字符组成，长度范围0~255
  --regionId
    optional    string    body    当前link所在的region值，由不包含“<”、“>”的字符组成，长度范围1~50
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifyLinks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyLinks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domainType": "value",
    "href": "value",
    "iconName": "value",
    "key": "value",
    "regionId": "value",
    "text": "value",
    "type": "value"
  },
  "path": {
    "seq_id": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyLinks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operate": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
