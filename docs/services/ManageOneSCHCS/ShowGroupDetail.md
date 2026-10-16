# ShowGroupDetail

查询用户组详情。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/rest/vdc/v3.2/groups/2ab7110a69b24b91861264b62ab36e23"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|600次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.2/groups/{{group_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    用户组id。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowGroupDetail --cli-profile=profileName --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group": {
    "create_at": 1619164655233,
    "description": "xxx",
    "display_name": "xxx",
    "domain_id": "xxx",
    "domain_name": "xxx",
    "id": "xxx",
    "is_inherited": false,
    "name": "xxx",
    "tag": "all",
    "type": "custom",
    "vdc_id": "xxx",
    "vdc_level": 1,
    "vdc_name": "xxx"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
