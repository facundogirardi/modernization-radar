      * CPYLIQ - REGISTRO DE LIQUIDACION
       01  REG-LIQUIDA.
           05 LIQ-PRESTAMO        PIC 9(10).
           05 LIQ-PAGADO          PIC S9(11)V99 COMP-3.
           05 LIQ-CUOTA           PIC S9(11)V99 COMP-3.
           05 LIQ-FECHA           PIC 9(8).
           05 LIQ-FECHA-R REDEFINES LIQ-FECHA.
              10 LIQ-ANIO         PIC 9(4).
              10 LIQ-MES          PIC 9(2).
              10 LIQ-DIA          PIC 9(2).
