# RecognizeDrugReceptorPocket

检测受体口袋，检测类型基于配体，基于氨基酸残基，自动检测，自定义和全局对接

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/receptor/pocket`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --mode
    required    string    body    口袋识别的模式：自动、全局、配体、残基
  --receptor_file.source
    required    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --ligand_file.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --ligand_file.format
    optional    string    body    文件格式，支持PDB、SDF、MOL2、SMI，仅数据源为RAW时提供
  --ligand_file.source
    optional    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --ligand_file.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --receptor_file.add_hydrogen
    optional    boolean    body    增加氢原子
  --receptor_file.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --receptor_file.format
    optional    string    body    文件格式，仅支持PDB，仅数据源为RAW时提供
  --receptor_file.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --residues.[N]
    optional    array<string>    body    残基名称({氨基酸}:{链名}:{氨基酸序号})；样例：ALA:A:11
```

## 请求示例

1. 执行 `hcloud eiHealth RecognizeDrugReceptorPocket/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth RecognizeDrugReceptorPocket/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ligand_file": {
      "data": "value",
      "format": "value",
      "source": "value",
      "url": "value"
    },
    "mode": "value",
    "receptor_file": {
      "add_hydrogen": true,
      "data": "value",
      "format": "value",
      "source": "value",
      "url": "value"
    },
    "residues": [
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
hcloud eiHealth RecognizeDrugReceptorPocket/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  mode
    string    口袋识别的模式：自动、全局、配体、残基
  pockets.[N].center.[N]
    array<number>    口袋中心坐标；x, y, z轴的坐标
  pockets.[N].size.[N]
    array<number>    口袋尺寸大小；x, y, z轴的大小
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "mode": "AUTO",
  "pockets": [
    {
      "center": [
        1.3,
        23.4,
        -14.5
      ],
      "size": [
        10,
        10,
        10
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
