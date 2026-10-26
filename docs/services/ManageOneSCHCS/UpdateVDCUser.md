# UpdateVDCUser

修改用户信息。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X PUT  "https://{endpoint}/rest/vdc/v3.2/users/{user_id}"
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
- 请求方式：`PUT /rest/vdc/v3.2/users/{{user_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --user_id
    required    string    path    用户id。
  --user.access_mode
    optional    string    body    访问方式，取值0、1、2， 分别表示控制台访问或编程访问、控制台访问、编程访问。
  --user.areacode
    optional    string    body    国际区号，长度：0到10个字符。
  --user.description
    optional    string    body    说明，不能包含<或>字符，长度：0到255个字符。
  --user.display_name
    optional    string    body    用户别名，由除">"和"<"之外的字符组成，0-128个字符。
  --user.email
    optional    string    body    邮箱，符合邮箱格式，长度：0到64个字符。
  --user.enabled
    optional    string    body    用户状态，枚举值：true或false，默认为true。为false时，表示用户处于停用状态
  --user.is_encrypt
    optional    boolean    body    是否加密密码，枚举：true或false，默认是false，为true表示加密密码。
  --user.phone
    optional    string    body    手机号，长度：0到32个字符 。中国手机号长度为11个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateVDCUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateVDCUser --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "user": {
      "access_mode": "value",
      "areacode": "value",
      "description": "value",
      "display_name": "value",
      "email": "value",
      "enabled": "value",
      "is_encrypt": true,
      "phone": "value"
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
hcloud ManageOneSCHCS UpdateVDCUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
