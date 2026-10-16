# CreateVdcAgency

创建租户支持的云服务委托。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://{endpoint}/rest/vdc/v3.0/vdc-agencies"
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
- 请求方式：`POST /rest/vdc/v3.0/vdc-agencies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agency.domain_id
    required    string    body    租户ID。
  --agency.duration
    required    string    body    委托关系持续时间，取值范围：FOREVER，ONEDAY；默认取值 FOREVER。
  --agency.name
    required    string    body    委托名称，只能由英文字母（不区分大小写）、数字、中文、空格或特殊字符-_,.组成。长度范围是1到64位。
  --agency.trust_domain_name
    required    string    body    被委托租户名称。
  --agency.description
    optional    string    body    委托的描述。
  --agency.display_name
    optional    string    body    委托显示名称。
  --agency.region_id
    optional    string    body    区域ID。
  --agency.tag
    optional    string    body    SM场景委托标签。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateVdcAgency --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateVdcAgency --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency": {
      "description": "value",
      "display_name": "value",
      "domain_id": "value",
      "duration": "value",
      "name": "value",
      "region_id": "value",
      "tag": "value",
      "trust_domain_name": "value"
    }
  }
}
```

```bash
hcloud ManageOneSCHCS CreateVdcAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "agency": {
    "create_time": "2023-03-07 01:39:08.0",
    "description": "",
    "domain_id": "ffc8ff410bed405db4574a237213247e",
    "duration": "FOREVER",
    "expire_time": null,
    "id": "40fe40c1e4d44e42820a83079a984d7f",
    "name": "agency-test",
    "trust_domain_id": "f064516f12964af4925a67852e104b76",
    "trust_domain_name": "xxx"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
