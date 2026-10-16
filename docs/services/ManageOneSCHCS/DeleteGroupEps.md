# DeleteGroupEps

用户组取消授权企业项目。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X DELETE "https://{endpoint}/v1.0/enterprise-projects/5aa119a8-d25b-45a7-8d1b-88e127885635/groups/xxx/role/xxx"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|180次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`DELETE /v1.0/enterprise-projects/{{enterprise_project_id}}/groups/{{group_id}}/roles/{{role_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    required    string    path    企业项目 ID。
  --group_id
    required    string    path    用户组 ID。
  --role_id
    required    string    path    策略 ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS DeleteGroupEps --cli-profile=profileName --enterprise_project_id=value --group_id=value --role_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
