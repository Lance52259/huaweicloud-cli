# ChangeResource

规格变更接口

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/change-resource`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --change_mode
    required    integer    body    规格变更类型：10：升配；30：降配；40：续费；60：扩容；70：切换操作系统
  --resource_id
    required    string    body    资源id
  --resource_spec_code
    required    string    body    资源规格编码
  --product_id
    optional    string    body    产品id
  --promotion_info
    optional    string    body    促销信息
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ChangeResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ChangeResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "change_mode": 1,
    "product_id": "value",
    "promotion_info": "value",
    "resource_id": "value",
    "resource_spec_code": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ChangeResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
