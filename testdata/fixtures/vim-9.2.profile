SCRIPT  /home/user/project/autoload/current.vim
Sourced 1 time
Total time:   0.087413000
 Self time:   0.087404000

count     total (s)      self (s)
                            " A comment on the first line
    1              0.000015000 let s:config = {
                                  \ 'a': 1,
                                  "\ a comment between continuation lines
                                  \ 'b': 2,
                                  \ }
                            
    1              0.000009000 function! s:choose(flag) abort
                              let l:list = [
                                    \ 1,
                                    "\ a comment between continuation lines
                                    \ 2,
                                    \ ]
                            
                              " a comment inside a function
                              if a:flag
                                return l:list[0]
                              endif
                              return get(
                                    \ l:list,
                                    \ 1,
                                    \ )
                            endfunction
                            
    1              0.000001000 function! s:unused() abort
                              return 0
                            endfunction
                            
    1   0.000016000   0.000009000 call s:choose(v:true)
    1   0.000004000   0.000002000 call s:choose(v:true)
100001              0.025051000 for s:i in range(100000)
100000              0.037781000   let s:last = s:i
100001              0.017140000 endfor
    1              0.000003000 if exists('s:never')
                              let s:skipped = 1
    1              0.000005000 endif

FUNCTION  <SNR>1_unused()
    Defined: ~/project/autoload/current.vim:25
Called 0 times
Total time:   0.000000000
 Self time:   0.000000000

count     total (s)      self (s)
                                    return 0

FUNCTION  <SNR>1_choose()
    Defined: ~/project/autoload/current.vim:8
Called 2 times
Total time:   0.000009000
 Self time:   0.000009000

count     total (s)      self (s)
    2                 0.000002000   let l:list = [ 1, 2, ]
                                  
                                    " a comment inside a function
    2                 0.000000000   if a:flag
    2                 0.000003000     return l:list[0]
                                    endif
                                    return get( l:list, 1, )

FUNCTIONS SORTED ON TOTAL TIME
count     total (s)      self (s)  function
    2   0.000009000                <SNR>1_choose()
                                   <SNR>1_unused()

FUNCTIONS SORTED ON SELF TIME
count     total (s)      self (s)  function
    2                 0.000009000  <SNR>1_choose()
                                   <SNR>1_unused()

