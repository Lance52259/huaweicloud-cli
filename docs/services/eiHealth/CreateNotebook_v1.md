# CreateNotebook

创建notebook

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/notebooks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --flavor.cpu
    required    number    body    notebook占用的cpu,0.1核为100m,单位为"C"
  --flavor.gpu
    required    number    body    notebook占用的gpu，0.1为使用单卡10%，1为占满单个显卡，1+为使用多个显卡
  --flavor.memory
    required    number    body    notebook占用的内存,单位为"G"
  --image.image_type
    required    string    body    -
  --name
    required    string    body    notebook名称，取值范围[1,63],仅支持小写字母、数字、中划线(-),开始只能是小写字母，结束只能是小写字母或数字
  --storages.[N].path
    required    string    body    notebook存储路径
  --description
    optional    string    body    描述信息，取值范围[0,1024]
  --flavor.cpu_type
    optional    string    body    **参数解释**：
    cpu架构类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * X86: X86架构
    * ARM：ARM架构
    **默认取值**：
    X86
  --flavor.gpu_type
    optional    string    body    **参数解释**：
    gpu架构类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * GPU：支持GPU
    * [Snt9：支持Snt9](tag:hws)
    **默认取值**：
    不涉及
  --image.image_info.image_name
    optional    string    body    镜像名
  --image.image_info.image_tag
    optional    string    body    镜像tag名
  --image.image_info.profile
    optional    string    body    -
  --image.image_info.source_project_name
    optional    string    body    源项目名
  --storages.[N].mount_path
    optional    string    body    挂载路径，由于目前暂不支持自定义挂载，暂不开放
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateNotebook/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateNotebook/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "description",
    "flavor": {
      "cpu": 1,
      "cpu_type": "X86",
      "gpu": 0,
      "gpu_type": "GPU",
      "memory": 100
    },
    "image": {
      "image_info": {
        "image_name": "mul-kernel-cpu-cp27",
        "image_tag": "3.1.0-latest",
        "profile": "PY3",
        "source_project_name": "atelier"
      },
      "image_type": "SYSTEM"
    },
    "name": "notebook-{@UniqueIndex}",
    "storages": [
      {
        "mount_path": "/example",
        "path": "project_name:/example"
      }
    ]
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth CreateNotebook/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    notebook ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "fce1376b-72f9-4d15-9f95-9b533cb96fda"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
