# ConvertPlantUml2Diagram

将plantuml代码转换成CM模型图

- 云服务：CodeArtsModeling（CodeArtsModeling）
- 接口版本：v1
- 请求方式：`POST /CloudModelingDrawioSvr/v1/modelproject/plant-uml/convert-to-diagram`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --diagramUUID
    optional    string    query    diagramUUID
  --is_clear
    optional    boolean    query    是否清空图中元素
  --plant_uml_code
    required    string    body    plantuml代码
  --project_space_uuid
    required    string    body    模型工程uuid
  --version_uuid
    required    string    body    版本分支uuid
  --diagram_name
    optional    string    body    图名称
  --link_element_uuids.[N]
    optional    array<string>    body    引用元素uuid
  --package_uuid
    optional    string    body    包UUID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsModeling ConvertPlantUml2Diagram --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsModeling ConvertPlantUml2Diagram --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "diagram_name": "",
    "link_element_uuids": [
      {}
    ],
    "package_uuid": "",
    "plant_uml_code": "",
    "project_space_uuid": "08fec879099a4494b541d7818ff095e0",
    "version_uuid": ""
  },
  "query": {
    "diagramUUID": "value",
    "is_clear": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsModeling ConvertPlantUml2Diagram --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    接口返回的状态信息
  totals
    integer    对象的总条数
  content
    object    返回的数据
  exceptionData
    string    异常信息
  type
    string    区分对象类型
  errorCode
    string    错误码
  exceptionSystem
    string    系统运行异常信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
