# UpdateModelDefinition

更新模型，会生成新版本

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`PUT /v1/workspaces/{{workspace_id}}/models/{{model_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --model_id
    required    string    path    Service ID
  --workspace_id
    required    string    path    工作空间ID
  --current_version_id
    optional    string    body    模型版本ID，32~36位的英文、数字、短横组合，系统自动生成无法修改，输入不生效。
  --description
    optional    string    body    描述信息
  --name
    optional    string    body    一个Model的名称，只能包含中文、字母、数字、下划线、中划线、点、空格
  --version.config.llm_model_config.base_model_type
    optional    string    body    类型请从ListBaseModels列举基模型接口响应中获取
  --version.config.llm_model_config.model_path
    optional    string    body    模型文件路径
  --version.description
    optional    string    body    描述信息
  --version.name
    optional    string    body    模型版本名称, 只能包含中文、字母、数字、下划线、中划线、点、空格
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric UpdateModelDefinition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric UpdateModelDefinition --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "current_version_id": "value",
    "description": "value",
    "name": "value",
    "version": {
      "config": {
        "llm_model_config": {
          "base_model_type": "value",
          "model_path": "value"
        }
      },
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "model_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric UpdateModelDefinition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
