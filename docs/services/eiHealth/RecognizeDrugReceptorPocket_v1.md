# RecognizeDrugReceptorPocket

检测受体口袋，检测类型基于配体，基于氨基酸残基，自动检测，自定义和全局对接

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/receptor/pocket`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth RecognizeDrugReceptorPocket/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth RecognizeDrugReceptorPocket/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ligand_file": {
      "data": "raw_data",
      "format": "PDB",
      "source": "EXTRANET",
      "url": "https://files.rcsb.org/download/1TQN.pdb"
    },
    "mode": "AUTO",
    "receptor_file": {
      "add_hydrogen": true,
      "data": "raw_data",
      "format": "PDB",
      "source": "EXTRANET",
      "url": "https://files.rcsb.org/download/1TQN.pdb"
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth RecognizeDrugReceptorPocket/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
