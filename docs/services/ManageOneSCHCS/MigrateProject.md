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

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS MigrateProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS MigrateProject --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS MigrateProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
