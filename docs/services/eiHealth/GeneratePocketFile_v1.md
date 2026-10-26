# GeneratePocketFile

根据center、size、padding参数生成可渲染的口袋文件内容

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/toolkit/pocket`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID。
  --center.[N]
    required    array<number>    body    口袋中心坐标
  --padding
    required    number    body    口袋的padding值
  --size.[N]
    required    array<number>    body    口袋大小
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth GeneratePocketFile/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth GeneratePocketFile/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "center": [
      {}
    ],
    "padding": 1,
    "size": [
      {}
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
hcloud eiHealth GeneratePocketFile/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"HEADER    CORNERS OF BOX\nREMARK    CENTER (X Y Z)   0.0  0.0  0.0\nREMARK    DIMENSIONS (X Y Z)   10.0  10.0  10.0\nATOM      1  DUA BOX     1     -11.000 -11.000 -11.000\nATOM      2  DUB BOX     1      11.000 -11.000 -11.000\nATOM      3  DUC BOX     1      11.000 -11.000  11.000\nATOM      4  DUD BOX     1     -11.000 -11.000  11.000\nATOM      5  DUE BOX     1     -11.000  11.000 -11.000\nATOM      6  DUF BOX     1      11.000  11.000 -11.000\nATOM      7  DUG BOX     1      11.000  11.000  11.000\nATOM      8  DUH BOX     1     -11.000  11.000  11.000\nCONECT    1    2    4    5\nCONECT    2    1    3    6\nCONECT    3    2    4    7\nCONECT    4    1    3    8\nCONECT    5    1    6    8\nCONECT    6    2    5    7\nCONECT    7    3    6    8\nCONECT    8    4    5    7\n"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
