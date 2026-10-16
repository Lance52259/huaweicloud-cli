# ResetUserPassword

重置用户密码。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******"  -d "{json}" -X PUT "https://{endpoint}/rest/vdc/v3.0/users/2ab7110a69b24b91861264b62ab36e23/reset-password"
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
- 请求方式：`PUT /rest/vdc/v3.0/users/{{user_id}}/reset-password`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    用户id，长度：1到36个字符。
  --user.password
    required    string    body    密码，必须包含以下四种字符的三种： 大写字母、小写字母、数字、特殊字符(除<和>字符)，且必须包含特殊字符，不能包含名字正序或逆序。长度：8到32个字符
  --user.is_encrypt
    optional    boolean    body    是否加密密码，枚举：true或false，默认是false，为true表示加密密码。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ResetUserPassword --cli-profile=profileName --user_id=value --user.password=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
