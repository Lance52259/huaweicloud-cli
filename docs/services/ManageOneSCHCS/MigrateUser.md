# MigrateUser

迁移用户至指定VDC。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X PUT  "/rest/vdc/v3.1/users/59403875640e460a8a7fd1d52aca3e22/migrate-vdc/2eee1435-7074-4a55-83e6-3e14b62f5c20" 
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
- 请求方式：`PUT /rest/vdc/v3.1/users/{{user_id}}/migrate-vdc/{{vdc_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    用户ID，长度在1-36位之间的数字字母。
  --vdc_id
    required    string    path    VDC ID，长度在1-36位之间的数字字母。
  --is_remove_app
    required    string    body    是否自动移除1.0应用的授权，枚举：true或false，默认取值为true。
```

## 请求示例

```bash
hcloud ManageOneSCHCS MigrateUser --cli-profile=profileName --user_id=value --vdc_id=value --is_remove_app=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
