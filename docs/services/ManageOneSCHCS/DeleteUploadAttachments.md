# DeleteUploadAttachments

删除此次上传的附件及其所有信息
curl调用示例:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXX" -H 'Content-Type:application/json;charset=utf8' -X DELETE  https://accessip:port/rest/shoppingcart/v3.0/attachments/xxxxxxxx/all
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/shoppingcart/v3.0/attachments/{{object_id}}/all`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --object_id
    required    string    path    删除附件的object_id，页面生成的uuid值，提交订单时要与订单绑定。
```

## 请求示例

```bash
hcloud ManageOneSCHCS DeleteUploadAttachments --cli-profile=profileName --object_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
