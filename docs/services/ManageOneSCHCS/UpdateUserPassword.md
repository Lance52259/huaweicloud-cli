# UpdateUserPassword

修改用户密码。
接口已废弃，建议使用PUT /rest/vdc/v3.0/users/{user_id}/reset-password替代。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******"  -d "{json}" -X PUT "https://{endpoint}/rest/vdc/v3.0/users/02a360946d0c432ead6af207d4221813/password"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.0/users/{{user_id}}/password`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --user_id
    required    string    path    用户id，长度：1到36个字符。
  --user.original_password
    required    string    body    原始密码，必须包含以下四种字符的三种： 大写字母、小写字母、数字、特殊字符(除<和>字符)，且必须包含特殊字符，不能包含名字正序或逆序，长度：8到32个字符。
  --user.password
    required    string    body    新密码，必须包含以下四种字符的三种： 大写字母、小写字母、数字、特殊字符(除<和>字符)，且必须包含特殊字符，不能包含名字正序或逆序，长度：8到32个字符。
  --user.is_encrypt
    optional    boolean    body    是否加密密码，枚举：true或false，默认是false，为true表示加密密码。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateUserPassword --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateUserPassword --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "user": {
      "is_encrypt": true,
      "original_password": "value",
      "password": "value"
    }
  },
  "path": {
    "user_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateUserPassword --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
