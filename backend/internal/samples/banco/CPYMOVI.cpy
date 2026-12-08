      * CPYMOVI - REGISTRO DE INTERESES (SALIDA DE PRCALINT)
       01  REG-INTERES.
           05 INT-PRESTAMO        PIC 9(10).
           05 INT-INTERES         PIC S9(11)V99 COMP-3.
           05 INT-CUOTA           PIC S9(11)V99 COMP-3.
           05 INT-DIAS            PIC 9(3).
           05 INT-DIAS-X REDEFINES INT-DIAS PIC X(3).
       01  REG-INTERES-TRAILER REDEFINES REG-INTERES.
           05 TRL-MARCA           PIC X(10).
           05 TRL-CANTIDAD        PIC 9(9).
           05 FILLER              PIC X(6).
