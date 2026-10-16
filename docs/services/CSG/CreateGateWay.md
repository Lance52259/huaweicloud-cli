# CreateGateWay

创建云储存网关。
- 一个云储存网关关联一个线下具体的网关。

- 云服务：CSG（CSG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/gateway`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    云储存网关名称，最大支持长度为64个字节。只包含中文字符、英文字母（a-z、A-Z）、数字（0-9）、下划线（_）、中划线（-）
  --platform
    required    string    body    枚举，可取值为Physical
  --type
    required    string    body    云储存网关网关类型，枚举，可取值为FILE
  --version
    required    string    body    云储存网关版本，数字和点间隔的版本号，允许长度1-64
```

## 请求示例

1. 执行 `hcloud CSG CreateGateWay --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSG CreateGateWay --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "name": "value",
    "platform": "value",
    "type": "value",
    "version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CSG CreateGateWay --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "myGateway",
  "platform": "Vmware ESXi6.0",
  "type": "FILE",
  "version": "en-us"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
