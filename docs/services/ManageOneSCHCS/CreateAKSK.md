# CreateAKSK

创建对应用户的AK/SK。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST "https://ip:port/rest/v3.0/aks/a69881080c5e4ea08ae9f8417e291f5f"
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
- 请求方式：`POST /rest/v3.0/aks/{{user_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    生成Ak/SK用户的user id。长度：1到36个字符。
  --region_id
    optional    string    query    创建指定region的AK SK，为空表示创建中心region的 AK SK。
  --description
    optional    string    body    描述信息。不能包含<或>字符，长度：0到255个字符。
```

## 请求示例

```bash
hcloud ManageOneSCHCS CreateAKSK --cli-profile=profileName --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "credential": {
    "access": "",
    "create_time": "2016-08-24T06:27:26.000062Z",
    "expires_at": "2017-08-19T06:27:26.000062Z",
    "secret": "",
    "user_id": "fbb3e886377b495ca778f4a3a937372d"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
