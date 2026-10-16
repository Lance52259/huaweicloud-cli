# GeneratePocketFile

根据center、size、padding参数生成可渲染的口袋文件内容

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/toolkit/pocket`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud eiHealth GeneratePocketFile/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth GeneratePocketFile/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud eiHealth GeneratePocketFile/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
