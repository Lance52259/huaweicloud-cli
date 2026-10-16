# MigrateProject

迁移资源空间至指定VDC。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X PUT -d "{json}"  "https://{endpoint}/rest/vdc/v3.1/projects/8c9a4a2190514601b3cae1f7de2fc568/migrate-vdc/166bfad2-ae8d-47e5-96b7-2fc7e43a4d39" 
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
- 请求方式：`PUT /rest/vdc/v3.1/projects/{{project_id}}/migrate-vdc/{{vdc_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vdc_id
    required    string    path    VDC ID，长度在1-36位之间的数字字母。
  --dst_quota_unit
    optional    string    body    目标配额单元
  --migrate_to_default
    optional    boolean    body    是否同步迁移配额单元，云联邦场景使用。
  --src_quota_unit
    optional    string    body    源配额单元
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS MigrateProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS MigrateProject --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dst_quota_unit": "value",
    "migrate_to_default": true,
    "src_quota_unit": "value"
  },
  "path": {
    "project_id": "value",
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS MigrateProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
