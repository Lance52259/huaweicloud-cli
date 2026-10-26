# CreateService

创建服务

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/services`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    工作空间ID
  --name
    required    string    body    一个Service的名称，只能包含中文、字母、数字、下划线、中划线、点、空格
  --type
    required    string    body    Service的类型，可选值：
    - PGSQL_SERVICE：DWS Pay-By-Query
  --version.name
    required    string    body    Service版本号名称,只能包含中文、字母、数字、下划线、中划线、点、空格
  --description
    optional    string    body    描述信息
  --version.cap_white_list.[N]
    optional    array<string>    body    cap白名单,不填则表示对所有Cap生效
  --version.config.pgsql_service_config.pg_packages.path
    optional    string    body    PG包的zip文件的OBS路径
  --version.description
    optional    string    body    描述信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric CreateService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric CreateService --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "type": "value",
    "version": {
      "cap_white_list": [
        {}
      ],
      "config": {
        "pgsql_service_config": {
          "pg_packages": {
            "path": "value"
          }
        }
      },
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric CreateService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
