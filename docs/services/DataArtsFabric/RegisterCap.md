# RegisterCap

注册CAP

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/caps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    工作空间ID
  --category
    required    string    body    CAP分类： 1.RAY_CLUSTER：RAY_CLUSTER CAP, 2.KUBERAY_OPERATOR：KUBERAY_OPERATOR CAP, 3.YUANRONG： YuanRong CAP, 4.PODPOOL：Pod Pool CAP, 5.XDS：XDS CAP, 6.COLLECTOR：COLLECTOR CAP
  --format
    required    string    body    CAP格式：包括helm格式和yaml格式，取值范围为helm、yaml。
  --name
    required    string    body    一个Cap的名称，只能包含中文、字母、数字、下划线、中划线
  --architectures.[N]
    optional    array<string>    body    支持架构列表，取值范围：{x86_64, aarch64}，默认值为x86_64
  --description
    optional    string    body    描述
  --devices.[N]
    optional    array<string>    body    实例运行需要使用的硬件设备列表，取值范围：{CPU, NPU}，默认值为CPU
  --properties.{*}
    optional    string    body    扩展信息
  --version.container_softwares.[N].name
    optional    string    body    软件名称
  --version.container_softwares.[N].version
    optional    string    body    软件版本
  --version.dependency_cap_versions.[N].cap_id
    optional    string    body    CapId，32~36位的英文、数字、短横组合
  --version.dependency_cap_versions.[N].cap_version_id
    optional    string    body    CapVersionId，32~36位的英文、数字、短横组合
  --version.description
    optional    string    body    Cap版本描述
  --version.name
    optional    string    body    Cap版本号名称
  --version.path
    optional    string    body    地址
  --version.type
    optional    string    body    类型，比如OBS，未来可以支持其他来源
  --version.used_swr_images.[N]
    optional    array<string>    body    Cap使用的swr镜像信息。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric RegisterCap --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric RegisterCap --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "architectures": [
      {}
    ],
    "category": "value",
    "description": "value",
    "devices": [
      {}
    ],
    "format": "value",
    "name": "value",
    "properties": {
      "{*}": "value"
    },
    "version": {
      "container_softwares": [
        {
          "name": "value",
          "version": "value"
        }
      ],
      "dependency_cap_versions": [
        {
          "cap_id": "value",
          "cap_version_id": "value"
        }
      ],
      "description": "value",
      "name": "value",
      "path": "value",
      "type": "value",
      "used_swr_images": [
        {}
      ]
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
hcloud DataArtsFabric RegisterCap --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
