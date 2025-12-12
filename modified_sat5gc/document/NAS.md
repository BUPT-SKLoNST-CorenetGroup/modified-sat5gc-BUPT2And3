# TS 24.501——g51

cp9——General message format and information elements coding

## NAS message format

NAS格式使用标准的L3 message 参考：TS 24.007

<img src="images/image-20210521095312707.png" alt="image-20210521095312707" style="zoom:67%;" />

NAS message有两种类型，这里考虑第一种

1. plain 5GS NAS message
2. security protected 5GS NAS message

### <font color="red">plain 5GS NAS message</font>

<img src="images/image-20210521095755897.png" alt="image-20210521095755897" style="zoom:67%;" />

### security protected 5GS NAS message

<img src="images/image-20210521103151008.png" alt="image-20210521103151008" style="zoom:50%;" />

## IE Analysis for plain 5GS NAS message

### Extended protocol discriminator(EPD)

FROM:TS 24.007——g50 11.2.3.1.1

<img src="images/image-20210521100757297.png" alt="image-20210521100757297" style="zoom:50%;" />

### Security header type & spare half octet

<img src="images/image-20210521100901757.png" alt="image-20210521100901757" style="zoom:67%;" />

<img src="images/image-20210521101421466.png" alt="image-20210521101421466" style="zoom:50%;" />

### PDU session identity

FROM:TS 24.007——g50 11.2.3.1b

<img src="images/image-20210521101234676.png" alt="image-20210521101234676" style="zoom:67%;" />

### Procedure transaction identity

FROM:TS 24.007——g50 11.2.3.1a

<img src="images/image-20210521103406539.png" alt="image-20210521103406539" style="zoom:67%;" />

### Message types 



<img src="images/image-20210521093353629.png" alt="image-20210521093353629" style="zoom:67%;" />

### Other information elements

参考9.11