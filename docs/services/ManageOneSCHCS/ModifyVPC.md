# ModifyVPC

修改VPC，包括名称和描述。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/orchestration/v3.0/fcvpc/vpcs/{{vpc_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --region
    required    string    header    地域。
  --X-Language
    optional    string    header    语言信息。
  --vpc_id
    required    string    path    VPC ID。
  --cloud_infra_id
    required    string    body    云资源池ID。
  --description
    optional    string    body    修改后的VPC描述，长度范围是0-1024个字符。不能包含<和>。
  --name
    optional    string    body    修改后的VPC名称，名称为中文字符、英文字符、数字、中划线、下划线组成，长度范围是1-64个字符。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifyVPC --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyVPC --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "description": "value",
    "name": "value"
  },
  "path": {
    "vpc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyVPC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
